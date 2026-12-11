# retry

Package `leanretry/retry` runs a function again after it fails, waiting between attempts.

```go
func Do(ctx context.Context, attempts int, base time.Duration, fn func() error) error
```

- `fn` is called once. If it returns nil, `Do` returns nil straight away.
- Otherwise `fn` is called again after a wait, for at most `attempts` calls in total. If `attempts` is less than 1, `fn` is still called once.
- The wait before the first retry is `base`, before the second `2*base`, before the third `4*base`, and so on (doubling each time). No wait follows the last call.
- If every call fails, `Do` returns an error that wraps the error from the last call, so `errors.Is` and `errors.Unwrap` reach it. The message includes the number of calls made.
- If `ctx` is done while `Do` is waiting, `Do` stops at once without calling `fn` again and returns an error that wraps `ctx.Err()`.
- `Do` returns only after `fn` has returned for the last time (it does not leave goroutines running).
