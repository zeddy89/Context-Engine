# /test - Run Tests Command

Run project tests and report results.

## Usage
```
/test [pattern]
```

## Process
1. Detect project language/framework
2. Run appropriate test command
3. Parse and display results
4. Report pass/fail status

## Options
- `pattern`: Filter tests by pattern (optional)

## Examples
```
/test           # Run all tests
/test auth      # Run tests matching "auth"
```
