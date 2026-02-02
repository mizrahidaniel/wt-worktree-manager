package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]
	switch command {
	case "add":
		handleAdd(os.Args[2:])
	case "list", "ls":
		handleList()
	case "rm", "remove":
		handleRemove(os.Args[2:])
	case "prune":
		handlePrune()
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`wt - Git Worktree Manager

Usage:
  wt add <branch> [path]    Create a new worktree
  wt list                   List all worktrees
  wt rm <path>              Remove a worktree
  wt prune                  Remove deleted worktrees
  wt help                   Show this help

Examples:
  wt add feature-123              # Creates ../feature-123
  wt add hotfix my-hotfix         # Creates ../my-hotfix
  wt list                         # Show all worktrees
  wt rm ../feature-123            # Remove worktree
  wt prune                        # Cleanup deleted worktrees`)
}

func handleAdd(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Error: branch name required")
		fmt.Fprintln(os.Stderr, "Usage: wt add <branch> [path]")
		os.Exit(1)
	}

	branch := args[0]
	var path string

	if len(args) >= 2 {
		path = args[1]
	} else {
		// Default: create sibling directory with branch name
		cwd, _ := os.Getwd()
		parent := filepath.Dir(cwd)
		path = filepath.Join(parent, branch)
	}

	// Make path absolute
	absPath, err := filepath.Abs(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error resolving path: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Creating worktree for branch '%s' at %s\n", branch, absPath)

	cmd := exec.Command("git", "worktree", "add", absPath, branch)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "\nFailed to create worktree: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\n✓ Worktree created successfully\n")
	fmt.Printf("  cd %s\n", absPath)
}

func handleList() {
	cmd := exec.Command("git", "worktree", "list", "--porcelain")
	output, err := cmd.Output()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing worktrees: %v\n", err)
		os.Exit(1)
	}

	// Parse porcelain output
	lines := strings.Split(string(output), "\n")
	var worktrees []map[string]string
	current := make(map[string]string)

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			if len(current) > 0 {
				worktrees = append(worktrees, current)
				current = make(map[string]string)
			}
			continue
		}

		if strings.HasPrefix(line, "worktree ") {
			current["path"] = strings.TrimPrefix(line, "worktree ")
		} else if strings.HasPrefix(line, "branch ") {
			current["branch"] = strings.TrimPrefix(line, "branch ")
		} else if strings.HasPrefix(line, "HEAD ") {
			current["head"] = strings.TrimPrefix(line, "HEAD ")
		}
	}

	if len(current) > 0 {
		worktrees = append(worktrees, current)
	}

	// Display worktrees
	fmt.Println("Worktrees:")
	for _, wt := range worktrees {
		path := wt["path"]
		branch := wt["branch"]
		if branch == "" {
			branch = "(detached)"
		} else {
			// Strip refs/heads/ prefix
			branch = strings.TrimPrefix(branch, "refs/heads/")
		}

		// Get status
		status := getWorktreeStatus(path)

		fmt.Printf("  %-30s  %-30s  %s\n", filepath.Base(path), branch, status)
	}
}

func getWorktreeStatus(path string) string {
	cmd := exec.Command("git", "-C", path, "status", "--porcelain")
	output, err := cmd.Output()
	if err != nil {
		return "[error]"
	}

	if len(output) == 0 {
		return "[clean]"
	}

	changes := strings.Split(strings.TrimSpace(string(output)), "\n")
	return fmt.Sprintf("[%d files changed]", len(changes))
}

func handleRemove(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Error: path required")
		fmt.Fprintln(os.Stderr, "Usage: wt rm <path>")
		os.Exit(1)
	}

	path := args[0]
	absPath, err := filepath.Abs(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error resolving path: %v\n", err)
		os.Exit(1)
	}

	// Check for uncommitted changes
	cmd := exec.Command("git", "-C", absPath, "status", "--porcelain")
	output, err := cmd.Output()
	if err == nil && len(output) > 0 {
		fmt.Fprintf(os.Stderr, "⚠️  Warning: Worktree has uncommitted changes\n")
		fmt.Fprintf(os.Stderr, "   Path: %s\n\n", absPath)

		fmt.Print("Remove anyway? [y/N]: ")
		var response string
		fmt.Scanln(&response)
		if strings.ToLower(response) != "y" {
			fmt.Println("Cancelled")
			return
		}
	}

	fmt.Printf("Removing worktree: %s\n", absPath)

	cmd = exec.Command("git", "worktree", "remove", absPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "\nFailed to remove worktree: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("✓ Worktree removed successfully")
}

func handlePrune() {
	fmt.Println("Pruning deleted worktrees...")

	cmd := exec.Command("git", "worktree", "prune", "-v")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "\nFailed to prune worktrees: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("✓ Prune complete")
}
