package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Version はビルド時に設定される
var Version = "dev"

var rootCmd = &cobra.Command{
	Use:     "ghs",
	Short:   "Ghostty Session Manager",
	Long:    "ghs は Ghostty ターミナルのセッション（ウィンドウ/ペイン/ディレクトリ/プロセス）を保存・復元する CLI ツールです。",
	Version: Version,
	Run: func(cmd *cobra.Command, args []string) {
		if err := cmd.Help(); err != nil {
			fmt.Fprintf(os.Stderr, "エラー: %v\n", err)
		}
	},
}

// Execute はルートコマンドを実行する
func Execute() error {
	return rootCmd.Execute()
}
