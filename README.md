# Viper Env Override Fix

## Fix: Environment variable overrides for nested keys with KeyReplacer

### Problem
When `KeyReplacer` was enabled in Viper, environment variable overrides for nested
keys (e.g., `database.host`) could fail because the replacer logic didn't properly
map environment variable names back to config keys.

### Fix
Ensures that `AutomaticEnv` correctly resolves environment variable overrides for
nested keys when a `KeyReplacer` is configured.

### Test
```bash
go run main.go
```
