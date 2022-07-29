# tenlog
### Installation
Setup for private repository
```
GOPRIVATE=github.com/10hourlabs/tenlog
```
```
go get github.com/10hourlabs/tenlog
```

```go
func main() {
    dsn := "tentn.log"
    tenlog.SetAppName("tentn")
    tenlog.SetEnvName("dev")
    env := "dev"
    if env == "prod" || env == "staging" {
        env = "sentry"
        dsn = "https://<SENTRY_DSN>"
    }
    
    tenlog.SetLogger(env, dsn)
    tenlog.Error("Hello world, it works")
}
```