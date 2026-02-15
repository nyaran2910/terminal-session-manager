package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/nyaran/ghs/internal/session"
	"github.com/spf13/cobra"
)

var lsCmd = &cobra.Command{
	Use:     "ls",
	Aliases: []string{"list"},
	Short:   "保存済みセッションを一覧表示する",
	Long:    "保存されている全セッションを一覧で表示します。",
	Args:    cobra.NoArgs,
	RunE:    runLs,
}

func init() {
	rootCmd.AddCommand(lsCmd)
}

func runLs(cmd *cobra.Command, args []string) error {
	store, err := session.NewStore("")
	if err != nil {
		return fmt.Errorf("ストアの初期化に失敗: %w", err)
	}

	sessions, err := store.List()
	if err != nil {
		return fmt.Errorf("セッション一覧の取得に失敗: %w", err)
	}

	if len(sessions) == 0 {
		fmt.Fprintln(os.Stderr, "保存されているセッションはありません")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "名前\tウィンドウ数\tペイン数\t更新日時")
	fmt.Fprintln(w, "----\t----------\t------\t--------")

	for _, s := range sessions {
		fmt.Fprintf(w, "%s\t%d\t%d\t%s\n",
			s.Name,
			len(s.Windows),
			s.PaneCount(),
			s.UpdatedAt.Format("2006-01-02 15:04:05"),
		)
	}

	return w.Flush()
}
