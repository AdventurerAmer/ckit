package config

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

type LookupFunc = func(key string) (string, bool)

type KV struct {
	lookup LookupFunc
	errs   map[string]error
}

func NewKV(lookup LookupFunc) *KV {
	return &KV{
		lookup: lookup,
		errs:   make(map[string]error),
	}
}

func NewEnvKV() *KV {
	return &KV{
		lookup: os.LookupEnv,
		errs:   make(map[string]error),
	}
}

func (kv *KV) String(key string) string {
	val, ok := kv.get(key)
	if !ok {
		kv.mapErr(key, fmt.Errorf("key %q is missing", key))
		return ""
	}
	return val
}

func (kv *KV) StringOr(key string, def string) string {
	val, ok := kv.get(key)
	if ok {
		return val
	}
	return def
}

func (kv *KV) Int(key string) int {
	s, ok := kv.get(key)
	if !ok {
		kv.mapErr(key, fmt.Errorf("key %q is missing", key))
		return 0
	}
	return kv.parseInt(key, s)
}

func (kv *KV) IntOr(key string, def int) int {
	s, ok := kv.get(key)
	if !ok {
		return def
	}
	return kv.parseInt(key, s)
}

func (kv *KV) Bool(key string) bool {
	s, ok := kv.get(key)
	if !ok {
		kv.mapErr(key, fmt.Errorf("key %q is missing", key))
		return false
	}
	return kv.parseBool(key, s)
}

func (kv *KV) BoolOr(key string, def bool) bool {
	s, ok := kv.get(key)
	if !ok {
		return def
	}
	return kv.parseBool(key, s)
}

func (kv *KV) Float(key string) float64 {
	s, ok := kv.get(key)
	if !ok {
		kv.mapErr(key, fmt.Errorf("key %q is missing", key))
		return 0
	}
	return kv.parseFloat(key, s)
}

func (kv *KV) FloatOr(key string, def float64) float64 {
	s, ok := kv.get(key)
	if !ok {
		return def
	}
	return kv.parseFloat(key, s)
}

func (kv *KV) Duration(key string) time.Duration {
	s, ok := kv.get(key)
	if !ok {
		kv.mapErr(key, fmt.Errorf("key %q is missing", key))
		return 0
	}
	return kv.parseDuration(key, s)
}

func (kv *KV) DurationOr(key string, def time.Duration) time.Duration {
	s, ok := kv.get(key)
	if !ok {
		return def
	}
	return kv.parseDuration(key, s)
}

func (kv *KV) CSV(key string) []string {
	s, ok := kv.get(key)
	if !ok {
		kv.mapErr(key, fmt.Errorf("key %q is missing", key))
		return nil
	}
	return strings.Split(s, ",")
}

func (kv *KV) CSVOr(key string, def []string) []string {
	s, ok := kv.get(key)
	if !ok {
		return def
	}
	return strings.Split(s, ",")
}

func (kv *KV) Err() error {
	if kv == nil || len(kv.errs) == 0 {
		return nil
	}
	keys := slices.Sorted(maps.Keys(kv.errs))
	errs := make([]error, 0, len(keys))
	for _, key := range keys {
		errs = append(errs, kv.errs[key])
	}
	return errors.Join(errs...)
}

func (kv *KV) get(key string) (string, bool) {
	lookup := kv.lookup
	if kv.lookup == nil {
		lookup = os.LookupEnv
	}
	return lookup(key)
}

func (kv *KV) mapErr(key string, err error) {
	if kv.errs == nil {
		kv.errs = make(map[string]error)
	}
	kv.errs[key] = err
}

func (kv *KV) parseInt(key, s string) int {
	val, err := strconv.Atoi(s)
	if err != nil {
		kv.mapErr(key, fmt.Errorf("invalid int for key %q: %w", key, err))
		return 0
	}
	return val
}

func (kv *KV) parseBool(key, s string) bool {
	val, err := strconv.ParseBool(s)
	if err != nil {
		kv.mapErr(key, fmt.Errorf("invalid bool for key %q: %w", key, err))
		return false
	}
	return val
}

func (kv *KV) parseFloat(key, s string) float64 {
	val, err := strconv.ParseFloat(s, 64)
	if err != nil {
		kv.mapErr(key, fmt.Errorf("invalid float for key %q: %w", key, err))
		return 0
	}
	return val
}

func (kv *KV) parseDuration(key, s string) time.Duration {
	val, err := time.ParseDuration(s)
	if err != nil {
		kv.mapErr(key, fmt.Errorf("invalid duration for key %q: %w", key, err))
		return 0
	}
	return val
}
