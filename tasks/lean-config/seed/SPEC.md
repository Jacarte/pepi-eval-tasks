# config

Package `leanconfig/config` reads a small settings file of `key=value` lines and gives typed access to the values.

```go
func Parse(r io.Reader) (*Config, error)
func (c *Config) String(key, def string) string
func (c *Config) Int(key string, def int) (int, error)
func (c *Config) Bool(key string, def bool) (bool, error)
```

File format:

- Each line is `key=value`. The split is at the first `=`, so a value may contain `=`.
- Leading and trailing spaces and tabs are removed from the key and from the value. A value may be empty (`key=` gives an empty string, which is present).
- A line that is blank (after trimming) or whose first non-space character is `#` is ignored.
- A key that appears more than once keeps its last value.
- Values are plain text: there is no quoting, no escape handling, no sections and no interpolation.

Parse:

- An empty input is valid and gives a config with no keys.
- A non-blank, non-comment line with no `=`, or with an empty key, makes `Parse` return an error. The error message starts with `line N:` where N is the 1-based number of that physical line in the input (blank and comment lines count).

Getters:

- `String` returns the value of `key`, or `def` if the key is absent.
- `Int` returns `def` with a nil error if the key is absent. Otherwise it parses the value as a base-10 integer (an optional leading `-` or `+` is allowed) and returns an error if that fails. On error the returned int is 0.
- `Bool` returns `def` with a nil error if the key is absent. Otherwise it accepts exactly `1`, `t`, `T`, `TRUE`, `true`, `True`, `0`, `f`, `F`, `FALSE`, `false` and `False` (the values of `strconv.ParseBool`). Any other value, including `yes` and `on`, is an error. On error the returned bool is false.
