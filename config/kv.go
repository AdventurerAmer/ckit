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

func (kv *KV) OneOf(key string, allowed ...string) string {
	val, ok := kv.get(key)
	if !ok {
		kv.mapErr(key, fmt.Errorf("key %q is missing", key))
		return ""
	}
	if !slices.Contains(allowed, val) {
		kv.mapErr(key, fmt.Errorf("value of key %q can only be one of %+v", key, allowed))
		return ""
	}
	return val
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

func (kv *KV) Int(key string) int {
	s, ok := kv.get(key)
	if !ok {
		kv.mapErr(key, fmt.Errorf("key %q is missing", key))
		return 0
	}
	val, _ := kv.parseInt(key, s)
	return val
}

func (kv *KV) IntOr(key string, def int) int {
	s, ok := kv.get(key)
	if !ok {
		return def
	}
	val, _ := kv.parseInt(key, s)
	return val
}

func (kv *KV) IntRange(key string, min, max int) int {
	s, ok := kv.get(key)
	if !ok {
		kv.mapErr(key, fmt.Errorf("key %q is missing", key))
		return 0
	}
	val, err := kv.parseInt(key, s)
	if err != nil {
		return 0
	}
	if min > max {
		min, max = max, min
	}
	if val < min || val > max {
		kv.mapErr(key, fmt.Errorf("value of key %q is not between %d and %d", key, min, max))
		return 0
	}
	return val
}

func (kv *KV) Float(key string) float64 {
	s, ok := kv.get(key)
	if !ok {
		kv.mapErr(key, fmt.Errorf("key %q is missing", key))
		return 0
	}
	val, _ := kv.parseFloat(key, s)
	return val
}

func (kv *KV) FloatOr(key string, def float64) float64 {
	s, ok := kv.get(key)
	if !ok {
		return def
	}
	val, _ := kv.parseFloat(key, s)
	return val
}

func (kv *KV) FloatRange(key string, min, max float64) float64 {
	s, ok := kv.get(key)
	if !ok {
		kv.mapErr(key, fmt.Errorf("key %q is missing", key))
		return 0
	}
	val, err := kv.parseFloat(key, s)
	if err != nil {
		return 0
	}

	if min > max {
		min, max = max, min
	}

	if val < min || val > max {
		kv.mapErr(key, fmt.Errorf("value of key %q is not between %f and %f", key, min, max))
		return 0
	}

	return val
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

func (kv *KV) Duration(key string) time.Duration {
	s, ok := kv.get(key)
	if !ok {
		kv.mapErr(key, fmt.Errorf("key %q is missing", key))
		return 0
	}
	val, _ := kv.parseDuration(key, s)
	return val
}

func (kv *KV) DurationOr(key string, def time.Duration) time.Duration {
	s, ok := kv.get(key)
	if !ok {
		return def
	}
	val, _ := kv.parseDuration(key, s)
	return val
}

func (kv *KV) DurationRange(key string, min, max time.Duration) time.Duration {
	s, ok := kv.get(key)
	if !ok {
		kv.mapErr(key, fmt.Errorf("key %q is missing", key))
		return 0
	}
	val, err := kv.parseDuration(key, s)
	if err != nil {
		return time.Duration(0)
	}
	if min > max {
		min, max = max, min
	}
	if val < min || val > max {
		kv.mapErr(key, fmt.Errorf("value of key %q is not between %+v and %+v", key, min, max))
		return time.Duration(0)
	}
	return val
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

func (kv *KV) parseInt(key, s string) (int, error) {
	val, err := strconv.Atoi(s)
	if err != nil {
		kv.mapErr(key, fmt.Errorf("invalid int for key %q: %w", key, err))
		return 0, err
	}
	return val, nil
}

func (kv *KV) parseFloat(key, s string) (float64, error) {
	val, err := strconv.ParseFloat(s, 64)
	if err != nil {
		kv.mapErr(key, fmt.Errorf("invalid float for key %q: %w", key, err))
		return 0, err
	}
	return val, nil
}

func (kv *KV) parseBool(key, s string) bool {
	val, err := strconv.ParseBool(s)
	if err != nil {
		kv.mapErr(key, fmt.Errorf("invalid bool for key %q: %w", key, err))
		return false
	}
	return val
}

func (kv *KV) parseDuration(key, s string) (time.Duration, error) {
	val, err := time.ParseDuration(s)
	if err != nil {
		kv.mapErr(key, fmt.Errorf("invalid duration for key %q: %w", key, err))
		return time.Duration(0), err
	}
	return val, nil
}
