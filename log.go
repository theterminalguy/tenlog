package tenlog

import (
	"encoding/json"
	"fmt"
	"log"
	"runtime"
)

type LogLevel string

var (
	defaultAppName = "undefined"
	defaultEnv     = "dev"
	loggerDsn      = "undefined"
	loggerService  = "undefined"
)

// Entry defines a log entry.
type LogEntry struct {
	Message  string `json:"message"`
	Severity string `json:"severity,omitempty"`
	Trace    string `json:"logging.googleapis.com/trace,omitempty"`

	// Logs Explorer allows filtering and display of this as `jsonPayload.component`.
	Component interface{} `json:"component,omitempty"`
	Env       string      `json:"env"`
	File      string      `json:"file"`
	Line      int         `json:"line"`
	//HttpRequest Request     `json:"httpRequest"`
}

type Request struct {
	RequestMethod string `json:"request_method"`
	Status        string `json:"status"`
}

type StorageManager interface {
	Store(data string)
}

const (
	CRITICAL LogLevel = "CRITICAL"
	DEBUG    LogLevel = "DEBUG"
	INFO     LogLevel = "INFO"
	WARN     LogLevel = "WARN"
	ERROR    LogLevel = "ERROR"
	NOTICE   LogLevel = "NOTICE"
)

func init() {
	// Disable log prefixes such as the default timestamp.
	// Prefix text prevents the message from being parsed as JSON.
	// A timestamp is added when shipping logs to Cloud Logging.
	log.SetFlags(0)
}

func NewLogEntry() *LogEntry {
	l := &LogEntry{
		Message: fmt.Sprintf("%s | %s", defaultAppName, defaultEnv),
		Env:     defaultEnv,
	}
	return l
}

func Info(i ...interface{}) {
	l := NewLogEntry()
	l.Severity = string(INFO)
	l.Component = i
	l.log()
}

func Debug(i ...interface{}) {
	l := NewLogEntry()
	l.Severity = string(DEBUG)
	l.Component = i
	l.log()
}
func Warn(i ...interface{}) {
	l := NewLogEntry()
	l.Severity = string(WARN)
	l.Component = i
	l.log()
}

func Notice(i ...interface{}) {
	l := NewLogEntry()
	l.Severity = string(NOTICE)
	l.Component = i
	l.log()
}
func Error(i ...interface{}) {
	l := NewLogEntry()
	l.Severity = string(ERROR)
	l.Component = i
	l.log()
}
func Critical(i ...interface{}) {
	l := NewLogEntry()
	l.Severity = string(CRITICAL)
	l.Component = i
	l.log()
}

func SetLogger(service string, dsn string) {
	loggerService = service
	loggerDsn = dsn
}

func SetAppName(appName string) {
	defaultAppName = appName
}

func SetEnvName(env string) {
	defaultEnv = env
}

// String renders an entry structure to the JSON format expected by Cloud Logging.
func (l LogEntry) String() string {
	if l.Severity == "" {
		l.Severity = "INFO"
	}
	out, err := json.Marshal(l)
	if err != nil {
		log.Printf("json.Marshal: %v", err)
	}
	return string(out)
}

func (l *LogEntry) log() {
	_, file, line, _ := runtime.Caller(2) // TODO: This should be a blog post
	l.File = file
	l.Line = line

	j, _ := json.Marshal(l)
	setLogger(string(j))
}

func setLogger(log string) {
	name := loggerService
	storage := map[string]StorageManager{
		"dev":    NewDevLogger(loggerDsn),
		"sentry": NewSentryLogger(loggerDsn),
	}
	if _, ok := storage[name]; !ok {
		name = "dev"
	}
	storage[name].Store(log)
}
