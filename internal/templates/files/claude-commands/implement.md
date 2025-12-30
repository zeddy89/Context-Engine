# /implement - Feature Implementation Command

Implement the next feature from feature_list.json.

## Usage
```
/implement [feature_id]
```

## Process
1. Load feature_list.json
2. Select next implementable feature (or specified feature_id)
3. Check dependencies are satisfied
4. Implement the feature following project patterns
5. Run tests to verify implementation
6. Mark feature as complete if tests pass

## Options
- `feature_id`: Specific feature to implement (optional)

## Example
```
/implement F005
```
