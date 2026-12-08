package log_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/moov-io/base/log"

	"github.com/stretchr/testify/require"
)

type customLogger struct {
	fields map[string]interface{}
	lines  *[]string
}

func newCustomLogger() *customLogger {
	return &customLogger{fields: map[string]interface{}{}, lines: &[]string{}}
}

func (c *customLogger) clone() *customLogger {
	fields := make(map[string]interface{}, len(c.fields))
	for k, v := range c.fields {
		fields[k] = v
	}
	return &customLogger{fields: fields, lines: c.lines}
}

func (c *customLogger) Set(key string, value log.Valuer) log.Logger {
	next := c.clone()
	next.fields[key] = value.Value()
	return next
}

func (c *customLogger) With(ctxs ...log.Context) log.Logger {
	next := c.clone()
	for _, ctx := range ctxs {
		for k, v := range ctx.Context() {
			next.fields[k] = v.Value()
		}
	}
	return next
}

func (c *customLogger) Details() map[string]interface{} { return c.fields }
func (c *customLogger) Debug() log.Logger               { return c }
func (c *customLogger) Info() log.Logger                { return c }
func (c *customLogger) Warn() log.Logger                { return c }
func (c *customLogger) Error() log.Logger               { return c }
func (c *customLogger) Fatal() log.Logger               { return c }

func (c *customLogger) Log(message string) {
	*c.lines = append(*c.lines, fmt.Sprintf("%s %v", message, c.fields))
}

func (c *customLogger) Logf(format string, args ...interface{}) {
	c.Log(fmt.Sprintf(format, args...))
}

func (c *customLogger) Send() { c.Log("") }

func (c *customLogger) LogError(err error) log.LoggedError {
	c.Set("errored", log.Bool(true)).Log(err.Error())
	return log.NewLoggedError(err)
}

func (c *customLogger) LogErrorf(format string, args ...interface{}) log.LoggedError {
	return c.LogError(fmt.Errorf(format, args...))
}

var _ log.Logger = (*customLogger)(nil)

type orderContext struct{ id int }

func (o orderContext) Context() map[string]log.Valuer {
	return log.Fields{"order_id": log.Int(o.id)}
}

func TestCustomLogger__Valuer(t *testing.T) {
	var logger log.Logger = newCustomLogger()

	logger = logger.Set("name", log.String("alice")).Set("age", log.Int(30)).Set("nil", log.StringOrNil(nil))

	require.Equal(t, "alice", logger.Details()["name"])
	require.Equal(t, 30, logger.Details()["age"])
	require.Nil(t, logger.Details()["nil"])
}

func TestCustomLogger__Context(t *testing.T) {
	logger := newCustomLogger()

	logger.With(orderContext{id: 7}).Info().Log("created")

	require.Equal(t, []string{"created map[order_id:7]"}, *logger.lines)
}

func TestCustomLogger__LogError(t *testing.T) {
	logger := newCustomLogger()
	cause := errors.New("boom")

	logged := logger.LogError(cause)
	require.Equal(t, cause, logged.Err())
	require.NoError(t, logged.Nil())

	logged = logger.LogErrorf("wrapped: %w", cause)
	require.ErrorIs(t, logged.Err(), cause)
	require.Len(t, *logger.lines, 2)
}

func TestNewLoggedError(t *testing.T) {
	cause := errors.New("boom")

	logged := log.NewLoggedError(cause)
	require.Equal(t, cause, logged.Err())
	require.NoError(t, logged.Nil())

	require.NoError(t, log.NewLoggedError(nil).Err())
}
