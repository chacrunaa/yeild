package loggertest

import (
	"sync"

	"template-service/internal/infrastructure/logger"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Entry is a single log record with parsed fields.
type Entry struct {
	Entry  zapcore.Entry
	Fields map[string]any
}

// Core is a zapcore.Core that accumulates all records in memory.
type Core struct {
	mu      sync.Mutex
	entries []Entry
}

// NewCore creates an empty accumulator.
func NewCore() *Core {
	return &Core{}
}

// NewLogger returns a logger based on Core and the Core itself for assertions.
func NewLogger() (*logger.Logger, *Core) {
	core := NewCore()
	return &logger.Logger{Logger: zap.New(core)}, core
}

// NewSilent returns a logger that writes nothing.
func NewSilent() *logger.Logger {
	return &logger.Logger{Logger: zap.NewNop()}
}

// Snapshot returns a copy of the accumulated records.
func (c *Core) Snapshot() []Entry {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]Entry, len(c.entries))
	copy(out, c.entries)
	return out
}

// Enabled is always on — we write any level.
func (c *Core) Enabled(zapcore.Level) bool { return true }

// With returns a clone of Core with the accumulated zap.With fields.
func (c *Core) With(fields []zapcore.Field) zapcore.Core {
	return &withCore{base: c, fields: fields}
}

// Check always adds the record — there is no level filtering.
func (c *Core) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	return ce.AddCore(ent, c)
}

// Write adds the record to the accumulator.
func (c *Core) Write(ent zapcore.Entry, fields []zapcore.Field) error {
	return c.writeWithBase(ent, nil, fields)
}

// Sync no-op — there is nowhere to write.
func (c *Core) Sync() error { return nil }

func (c *Core) writeWithBase(ent zapcore.Entry, base, added []zapcore.Field) error {
	enc := zapcore.NewMapObjectEncoder()
	for _, f := range base {
		f.AddTo(enc)
	}
	for _, f := range added {
		f.AddTo(enc)
	}

	c.mu.Lock()
	c.entries = append(c.entries, Entry{Entry: ent, Fields: enc.Fields})
	c.mu.Unlock()
	return nil
}

// withCore is a Core with already accumulated zap.With fields.
type withCore struct {
	base   *Core
	fields []zapcore.Field
}

func (w *withCore) Enabled(zapcore.Level) bool { return true }

func (w *withCore) With(fields []zapcore.Field) zapcore.Core {
	merged := make([]zapcore.Field, 0, len(w.fields)+len(fields))
	merged = append(merged, w.fields...)
	merged = append(merged, fields...)
	return &withCore{base: w.base, fields: merged}
}

func (w *withCore) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	return ce.AddCore(ent, w)
}

func (w *withCore) Write(ent zapcore.Entry, fields []zapcore.Field) error {
	return w.base.writeWithBase(ent, w.fields, fields)
}

func (w *withCore) Sync() error { return nil }
