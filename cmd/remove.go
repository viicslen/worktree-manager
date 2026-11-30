package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/spf13/cobra"
)

// removeCmd represents the remove command
var removeCmd = &cobra.Command{
	Use:     "remove <worktree-path>",
	Aliases: []string{"rm"},
	Short:   "Remove a worktree",
	Long: `Remove a worktree. If the worktree contains submodules,
it will automatically be removed using the --force flag to prevent errors.`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		wtPath := args[0]

		forceFlag, _ := cmd.Flags().GetBool("force")

		// Check for submodules
		if !forceFlag {
			if _, err := os.Stat(filepath.Join(wtPath, ".gitmodules")); err == nil {
				// .gitmodules exists, so we assume it has submodules
				forceFlag = true
			}
		}

		fmt.Printf("Removing worktree %s...\n", wtPath)

		gitArgs := []string{"worktree", "remove"}
		if forceFlag {
			gitArgs = append(gitArgs, "--force")
		}
		gitArgs = append(gitArgs, wtPath)

		remove := exec.Command("git", gitArgs...)
		remove.Stdout = os.Stdout
		remove.Stderr = os.Stderr

		if err := remove.Run(); err != nil {
			return fmt.Errorf("error removing worktree: %w", err)
		}

		fmt.Println("Worktree removed successfully.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(removeCmd)

	removeCmd.Flags().BoolP("force", "f", false, "Force removal of the worktree")
}
