#!/bin/sh
# Universal shell wrapper for wt command
# Works with bash, zsh, fish, and sh
# Install: Add to your PATH or source this file

wt() {
    # Find the actual wt binary
    WT_BIN=""
    
    # Try local dev binary first
    if [ -f "$(pwd)/bin/wt-dev" ]; then
        WT_BIN="$(pwd)/bin/wt-dev"
    elif [ -f "$(pwd)/bin/wt" ]; then
        WT_BIN="$(pwd)/bin/wt"
    fi

    # Try to find binary in main repository (if in a worktree)
    if [ -z "$WT_BIN" ] && command -v git >/dev/null 2>&1; then
        GIT_COMMON_DIR=$(git rev-parse --git-common-dir 2>/dev/null)
        if [ -n "$GIT_COMMON_DIR" ]; then
             # Handle relative paths
             case "$GIT_COMMON_DIR" in
                 /*) ;;
                 *) GIT_COMMON_DIR="$(pwd)/$GIT_COMMON_DIR" ;;
             esac
             
             REPO_ROOT=$(dirname "$GIT_COMMON_DIR")
             if [ -f "$REPO_ROOT/bin/wt-dev" ]; then
                 WT_BIN="$REPO_ROOT/bin/wt-dev"
             elif [ -f "$REPO_ROOT/bin/wt" ]; then
                 WT_BIN="$REPO_ROOT/bin/wt"
             fi
        fi
    fi
    
    # Try PATH
    if [ -z "$WT_BIN" ]; then
        WT_BIN=$(command -v wt 2>/dev/null)
    fi
    
    # Fallback locations
    if [ -z "$WT_BIN" ]; then
        if [ -f "$HOME/bin/wt" ]; then
            WT_BIN="$HOME/bin/wt"
        elif [ -f "/usr/local/bin/wt" ]; then
            WT_BIN="/usr/local/bin/wt"
        fi
    fi
    
    if [ -z "$WT_BIN" ]; then
        echo "Error: wt binary not found" >&2
        return 1
    fi
    
    # Run wt and capture output
    OUTPUT=$($WT_BIN "$@" 2>&1)
    EXIT_CODE=$?
    
    # Extract the last line which should be the cd command
    CD_CMD=$(echo "$OUTPUT" | tail -n 1)
    
    # Check if it's a cd command
    if echo "$CD_CMD" | grep -q "^cd "; then
        # Print all output except the cd command
        echo "$OUTPUT" | head -n -1
        # Execute the cd command in current shell
        eval "$CD_CMD"
    else
        # No cd command, just print output
        echo "$OUTPUT"
    fi
    
    return $EXIT_CODE
}

