package ghostty

/*
#include <libproc.h>
#include <sys/sysctl.h>
#include <sys/proc_info.h>
#include <stdlib.h>
#include <string.h>

// プロセスの cwd を取得する
static int get_proc_cwd(int pid, char *buf, int bufsize) {
    struct proc_vnodepathinfo vpi;
    int ret = proc_pidinfo(pid, PROC_PIDVNODEPATHINFO, 0, &vpi, sizeof(vpi));
    if (ret <= 0) {
        return -1;
    }
    strncpy(buf, vpi.pvi_cdir.vip_path, bufsize - 1);
    buf[bufsize - 1] = '\0';
    return 0;
}

// プロセスの子 PID 一覧を取得する
// 戻り値: 子プロセスの数（エラー時は -1）
static int get_child_pids(int ppid, int *pids, int max_pids) {
    int n = proc_listchildpids(ppid, NULL, 0);
    if (n <= 0) {
        return 0;
    }
    int count = n;
    if (count > max_pids) {
        count = max_pids;
    }
    int buf_size = count * sizeof(int);
    n = proc_listchildpids(ppid, pids, buf_size);
    if (n <= 0) {
        return 0;
    }
    if (n < count) {
        return n;
    }
    return count;
}

// プロセスの実行ファイルパスを取得する
static int get_proc_path(int pid, char *buf, int bufsize) {
    int ret = proc_pidpath(pid, buf, bufsize);
    if (ret <= 0) {
        return -1;
    }
    return 0;
}
*/
import "C"

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

const maxPIDs = 256
const maxPathLen = 1024

// ProcessInfo はプロセスの情報を表す
type ProcessInfo struct {
	PID     int
	Command string
	Args    []string
	Cwd     string
}

// FindGhosttyPID は Ghostty のメインプロセスの PID を取得する
func FindGhosttyPID() (int, error) {
	out, err := exec.Command("pgrep", "-x", "ghostty").Output()
	if err != nil {
		return 0, fmt.Errorf("Ghostty が起動していません")
	}

	lines := strings.TrimSpace(string(out))
	if lines == "" {
		return 0, fmt.Errorf("Ghostty が起動していません")
	}

	pidStrs := strings.Split(lines, "\n")
	var candidates []int
	for _, pidStr := range pidStrs {
		pidStr = strings.TrimSpace(pidStr)
		if pidStr == "" {
			continue
		}
		pid, parseErr := strconv.Atoi(pidStr)
		if parseErr != nil {
			continue
		}
		candidates = append(candidates, pid)
	}
	if len(candidates) == 0 {
		return 0, fmt.Errorf("PID の取得に失敗しました")
	}

	// シェル子プロセスを持つ PID を優先
	for _, pid := range candidates {
		shells, err := FindShellProcesses(pid)
		if err == nil && len(shells) > 0 {
			return pid, nil
		}
	}

	// フォールバック: 最初の PID を使用
	return candidates[0], nil
}

// GetChildPIDs は指定した PID の子プロセスの PID 一覧を返す
func GetChildPIDs(ppid int) ([]int, error) {
	var cPIDs [maxPIDs]C.int
	count := C.get_child_pids(C.int(ppid), &cPIDs[0], C.int(maxPIDs))
	if count < 0 {
		return nil, fmt.Errorf("子プロセスの取得に失敗: pid=%d", ppid)
	}

	pids := make([]int, int(count))
	for i := 0; i < int(count); i++ {
		pids[i] = int(cPIDs[i])
	}
	return pids, nil
}

// GetProcessCwd は指定した PID のカレントディレクトリを返す
func GetProcessCwd(pid int) (string, error) {
	var buf [maxPathLen]C.char
	ret := C.get_proc_cwd(C.int(pid), &buf[0], C.int(maxPathLen))
	if ret < 0 {
		return "", fmt.Errorf("cwd の取得に失敗: pid=%d", pid)
	}
	return C.GoString(&buf[0]), nil
}

// GetProcessPath は指定した PID の実行ファイルパスを返す
func GetProcessPath(pid int) (string, error) {
	var buf [maxPathLen]C.char
	ret := C.get_proc_path(C.int(pid), &buf[0], C.int(maxPathLen))
	if ret < 0 {
		return "", fmt.Errorf("実行パスの取得に失敗: pid=%d", pid)
	}
	return C.GoString(&buf[0]), nil
}

// macOS sysctl 定数
const (
	ctlKern       = 1  // CTL_KERN
	kernProcargs2 = 49 // KERN_PROCARGS2
)

// GetProcessArgs は指定した PID のコマンドと引数を返す（KERN_PROCARGS2 使用）
func GetProcessArgs(pid int) (string, []string, error) {
	mib := []int32{
		ctlKern,
		kernProcargs2,
		int32(pid),
	}

	// まずバッファサイズを取得
	size := uintptr(0)
	_, _, errno := syscall.Syscall6(
		syscall.SYS___SYSCTL,
		uintptr(unsafe.Pointer(&mib[0])),
		uintptr(len(mib)),
		0,
		uintptr(unsafe.Pointer(&size)),
		0,
		0,
	)
	if errno != 0 {
		return "", nil, fmt.Errorf("sysctl サイズ取得に失敗: pid=%d, errno=%d", pid, errno)
	}

	buf := make([]byte, size)
	_, _, errno = syscall.Syscall6(
		syscall.SYS___SYSCTL,
		uintptr(unsafe.Pointer(&mib[0])),
		uintptr(len(mib)),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
		0,
		0,
	)
	if errno != 0 {
		return "", nil, fmt.Errorf("sysctl 取得に失敗: pid=%d, errno=%d", pid, errno)
	}

	buf = buf[:size]

	// 先頭 4 バイトは argc
	if len(buf) < 4 {
		return "", nil, fmt.Errorf("バッファが小さすぎます: pid=%d", pid)
	}
	argc := int(binary.LittleEndian.Uint32(buf[:4]))
	buf = buf[4:]

	// 実行ファイルパス（null terminated）
	nullIdx := bytes.IndexByte(buf, 0)
	if nullIdx < 0 {
		return "", nil, fmt.Errorf("実行パスの終端が見つかりません: pid=%d", pid)
	}
	execPath := string(buf[:nullIdx])
	buf = buf[nullIdx:]

	// null パディングをスキップ
	for len(buf) > 0 && buf[0] == 0 {
		buf = buf[1:]
	}

	// 引数を取得
	var args []string
	for i := 0; i < argc && len(buf) > 0; i++ {
		nullIdx = bytes.IndexByte(buf, 0)
		if nullIdx < 0 {
			args = append(args, string(buf))
			break
		}
		args = append(args, string(buf[:nullIdx]))
		buf = buf[nullIdx+1:]
	}

	// 最初の引数はコマンド名（パスの場合がある）
	command := filepath.Base(execPath)
	var cmdArgs []string
	if len(args) > 0 {
		command = filepath.Base(args[0])
	}
	if len(args) > 1 {
		cmdArgs = args[1:]
	}

	return command, cmdArgs, nil
}

// FindShellProcesses は Ghostty 配下のシェルプロセス情報を収集する
func FindShellProcesses(ghosttyPID int) ([]ProcessInfo, error) {
	// Ghostty の直接の子（login プロセス）を取得
	loginPIDs, err := GetChildPIDs(ghosttyPID)
	if err != nil {
		return nil, fmt.Errorf("Ghostty の子プロセスの取得に失敗: %w", err)
	}

	var shells []ProcessInfo
	for _, loginPID := range loginPIDs {
		// login の子（シェル）を取得
		shellPIDs, err := GetChildPIDs(loginPID)
		if err != nil {
			continue
		}
		for _, shellPID := range shellPIDs {
			info, err := buildProcessInfo(shellPID)
			if err != nil {
				continue
			}
			// シェルプロセスかどうかを判定
			if isShellProcess(info.Command) {
				shells = append(shells, *info)
			}
		}
	}

	return shells, nil
}

// FindForegroundProcess はシェルの子プロセス（フォアグラウンドプロセス）を検出する
func FindForegroundProcess(shellPID int) (*ProcessInfo, error) {
	childPIDs, err := GetChildPIDs(shellPID)
	if err != nil || len(childPIDs) == 0 {
		return nil, nil // 子プロセスなし = シェルのみ
	}

	// 直接の子プロセスの中で、シェルでないものを探す
	for _, childPID := range childPIDs {
		info, err := buildProcessInfo(childPID)
		if err != nil {
			continue
		}
		if !isShellProcess(info.Command) {
			return info, nil
		}
	}

	return nil, nil
}

func buildProcessInfo(pid int) (*ProcessInfo, error) {
	command, args, err := GetProcessArgs(pid)
	if err != nil {
		// フォールバック: proc_pidpath から取得
		path, pathErr := GetProcessPath(pid)
		if pathErr != nil {
			return nil, fmt.Errorf("プロセス情報の取得に失敗: pid=%d: %w", pid, err)
		}
		command = filepath.Base(path)
	}

	cwd, _ := GetProcessCwd(pid) // cwd 取得失敗は無視

	return &ProcessInfo{
		PID:     pid,
		Command: command,
		Args:    args,
		Cwd:     cwd,
	}, nil
}

// isShellProcess はプロセスがシェルかどうかを判定する
func isShellProcess(command string) bool {
	// login プレフィックスを除去（-/bin/zsh → zsh）
	name := strings.TrimPrefix(command, "-")
	name = filepath.Base(name)

	shells := []string{"bash", "zsh", "fish", "sh", "dash", "ksh", "csh", "tcsh", "login"}
	for _, s := range shells {
		if name == s {
			return true
		}
	}
	return false
}
