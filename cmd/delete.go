package cmd

import (
	"fmt"
	"os"

	"github.com/nyaran/ghs/internal/session"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:     "delete <セッション名>",
	Aliases: []string{"rm", "del"},
	Short:   "保存済みセッションを削除する",
	Long:    "指定されたセッションを削除します。",
	Args:    cobra.ExactArgs(1),
	RunE:    runDelete,
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}

func runDelete(cmd *cobra.Command, args []string) error {
	name := args[0]

	store, err := session.NewStore("")
	if err != nil {
		return fmt.Errorf("ストアの初期化に失敗: %w", err)
	}

	if err := store.Delete(name); err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "セッション '%s' を削除しました\n", name)
	return nil
}
