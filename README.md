# wt - Git Worktree Manager

A friendly CLI for managing Git worktrees - because `git worktree` commands are verbose and hard to remember.

## Installation

```bash
go install github.com/mizrahidaniel/wt-worktree-manager@latest
```

Or build from source:
```bash
git clone https://github.com/mizrahidaniel/wt-worktree-manager
cd wt-worktree-manager
go build -o wt
sudo mv wt /usr/local/bin/
```

## Usage

### Create a worktree
```bash
# Creates ../feature-branch from branch 'feature-branch'
wt add feature-branch

# Custom path
wt add feature-branch my-custom-path
```

### List worktrees
```bash
wt list
# Output:
#   feature-branch    refs/heads/feature-branch    [2 files changed]
#   main              refs/heads/main              [clean]
```

### Remove a worktree
```bash
# Safely remove with uncommitted change warnings
wt rm ../feature-branch
```

### Cleanup deleted worktrees
```bash
# Remove worktree references for deleted directories
wt prune
```

## Why Worktrees?

Git worktrees let you work on multiple branches simultaneously without stashing or switching. Perfect for:

- Working on multiple features at once
- Running tests while developing
- Quick hotfixes without disrupting current work
- Keeping main branch always clean and deployable

## License

MIT
