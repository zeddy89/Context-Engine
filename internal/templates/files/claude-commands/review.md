# /review - Code Review Command

Review recent changes for quality and issues.

## Usage
```
/review [files...]
```

## Process
1. Identify changed files (via git diff or specified)
2. Analyze each file for issues
3. Check coding standards
4. Verify error handling
5. Report findings

## Options
- `files`: Specific files to review (optional, defaults to changed files)

## Example
```
/review                    # Review all changed files
/review src/auth/*.go      # Review specific files
```
