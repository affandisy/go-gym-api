package logger

import (
	"os"

	"github.com/sirupsen/logrus"
)

var log *logrus.Logger

func Init() {
	log = logrus.New()

	log.SetOutput(os.Stdout)
	log.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: "2006-01-02 15:04:05",
		FieldMap: logrus.FieldMap{
			logrus.FieldKeyTime:  "timestamp",
			logrus.FieldKeyLevel: "level",
			logrus.FieldKeyMsg:   "message",
		},
	})

	log.SetLevel(logrus.DebugLevel)
}

func WithFields(fields map[string]interface{}) *logrus.Entry {
	return log.WithFields(fields)
}

func toFields(keysAndValues ...interface{}) logrus.Fields {
	fields := make(logrus.Fields)
	for i := 0; i < len(keysAndValues); i += 2 {
		if i+1 < len(keysAndValues) {
			key := keysAndValues[i].(string)
			fields[key] = keysAndValues[i+1]
		}
	}
	return fields
}

func Info(msg string, keysAndValues ...interface{}) {
	if len(keysAndValues) == 0 {
		log.Info(msg)
		return
	}

	log.WithFields(toFields(keysAndValues...)).Info(msg)
}

func Debug(msg string, keysAndValues ...interface{}) {
	if len(keysAndValues) == 0 {
		log.Debug(msg)
		return
	}
	log.WithFields(toFields(keysAndValues...)).Debug(msg)
}

func Warn(msg string, keysAndValues ...interface{}) {
	if len(keysAndValues) == 0 {
		log.Warn(msg)
		return
	}
	log.WithFields(toFields(keysAndValues...)).Warn(msg)
}

func Error(msg string, keysAndValues ...interface{}) {
	if len(keysAndValues) == 0 {
		log.Error(msg)
		return
	}
	log.WithFields(toFields(keysAndValues...)).Error(msg)
}

func Fatal(msg string, keysAndValues ...interface{}) {
	if len(keysAndValues) == 0 {
		log.Fatal(msg)
		return
	}
	log.WithFields(toFields(keysAndValues...)).Fatal(msg)
}

func Panic(msg string, keysAndValues ...interface{}) {
	if len(keysAndValues) == 0 {
		log.Panic(msg)
		return
	}
	log.WithFields(toFields(keysAndValues...)).Panic(msg)
}
