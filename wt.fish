# Fish shell wrapper for wt command
# Install this to ~/.config/fish/functions/wt.fish
# This enables automatic navigation when a worktree is created or navigated to

function wt
    # Find the actual wt binary (prefer local dev version, then PATH, then common locations)
    set wt_bin ""
    
    # First, try local dev binary in current repo
    if test -f (pwd)/bin/wt-dev
        set wt_bin (pwd)/bin/wt-dev
    else if test -f (pwd)/bin/wt
        set wt_bin (pwd)/bin/wt
    end

    # Try to find binary in main repository (if in a worktree)
    if test -z "$wt_bin" && type -q git
        set git_common_dir (git rev-parse --git-common-dir 2>/dev/null)
        if test -n "$git_common_dir"
            # Handle relative paths
            if not string match -q "/*" "$git_common_dir"
                set git_common_dir (pwd)/$git_common_dir
            end
            
            set repo_root (dirname "$git_common_dir")
            if test -f "$repo_root/bin/wt-dev"
                set wt_bin "$repo_root/bin/wt-dev"
            else if test -f "$repo_root/bin/wt"
                set wt_bin "$repo_root/bin/wt"
            end
        end
    end
    
    # If not found locally, try PATH
    if test -z "$wt_bin"
        set wt_bin (command -v wt)
    end
    
    # Fallback to common installation locations
    if test -z "$wt_bin"
        if test -f ~/bin/wt
            set wt_bin ~/bin/wt
        else if test -f /usr/local/bin/wt
            set wt_bin /usr/local/bin/wt
        end
    end
    
    if test -z "$wt_bin"
        echo "Error: wt binary not found. Please build it with 'make build' or install it."
        return 1
    end
    
    # Run the actual wt command with output displayed in real-time
    # Use tee to both display and capture output so user sees prompts before entering input
    set stdout_file (mktemp)
    set stderr_file (mktemp)
    
    # Run command with tee to duplicate stdout to both terminal and file
    # Stderr also needs to be displayed, so we use a background process to tee stderr
    # This allows real-time output display while still capturing for cd command extraction
    $wt_bin $argv 2>| tee $stderr_file >&2 | tee $stdout_file
    set exit_code $status
    
    # Read captured outputs
    set stdout_content (cat $stdout_file)
    set stderr_content (cat $stderr_file)
    
    # Check stderr for WT_NAVIGATE (backward compatibility)
    set nav_path ""
    for line in $stderr_content
        if string match -q "WT_NAVIGATE:*" $line
            set nav_path (echo $line | string replace "WT_NAVIGATE:" "" | string trim)
            break
        end
    end
    
    # Check last line of stdout for cd command
    set last_line (echo $stdout_content | tail -n 1)
    if string match -q "cd *" $last_line
        # Execute the cd command (output was already displayed via tee)
        eval $last_line
    else if test -n "$nav_path" && test -d "$nav_path"
        # Fallback: use WT_NAVIGATE if no cd command found
        cd "$nav_path"
    end
    
    # Clean up temp files
    rm -f $stdout_file $stderr_file
    
    return $exit_code
end

