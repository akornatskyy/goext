// Package binding updates struct from a values map.
package binding

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"time"

	"github.com/akornatskyy/goext/errorstate"
)

// Bind parses values and sets corresponding fields per binding tag of not
// nil struct pointer.
//
// Example:
//
//	package main
//
//	var m struct {
//		Test string `binding:"test"`
//	}
//
//	values := map[string][]string{"test": {"hello"}}
//	err := binding.Bind(&m, values)
//
// It supports the following types: string, int, uint, bool, time.Duration,
// time.Time, float, slice.
func Bind(m any, values map[string][]string) error {
	v := reflect.ValueOf(m)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return errors.New("expects not nil ptr")
	}
	v = v.Elem()
	if v.Kind() != reflect.Struct {
		return errors.New("expects ptr to struct")
	}
	var e *errorstate.ErrorState
	for i := 0; i < v.NumField(); i++ {
		tag := v.Type().Field(i).Tag
		name, ok := tag.Lookup("binding")
		if !ok {
			continue
		}
		if !v.Field(i).CanSet() {
			continue
		}
		value := values[name]
		if len(value) == 0 {
			continue
		}
		if err := setValues(v.Field(i), value, tag); err != nil {
			if e == nil {
				e = &errorstate.ErrorState{}
			}
			e.Add(&errorstate.Detail{
				Domain:   "binding",
				Type:     "field",
				Location: name,
				Reason:   err.Error(),
				Message:  "The input is not in supported format.",
			})
		}
	}
	if e == nil {
		return nil
	}
	return e
}

func setValues(v reflect.Value, values []string, tag reflect.StructTag) error {
	switch v.Kind() {
	case reflect.Slice:
		return setSlice(v, values, tag)
	default:
		return setValue(v, values[0], tag)
	}
}

func setValue(v reflect.Value, s string, tag reflect.StructTag) error {
	switch v.Kind() {
	case reflect.String:
		v.SetString(s)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32:
		return setInt(v, s)
	case reflect.Int64:
		if v.Type() == reflect.TypeOf(time.Duration(0)) {
			value, err := time.ParseDuration(s)
			if err != nil {
				return err
			}
			v.SetInt(int64(value))
			return nil
		}
		return setInt(v, s)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return setUint(v, s)
	case reflect.Float32, reflect.Float64:
		return setFloat(v, s)
	case reflect.Bool:
		b, err := strconv.ParseBool(s)
		if err != nil {
			if numErr, ok := err.(*strconv.NumError); ok {
				return numErr.Err
			}
			return err
		}
		v.SetBool(b)
	case reflect.Struct:
		if v.Type() == reflect.TypeOf(time.Time{}) {
			return setTime(v, s, tag)
		}
	}
	return nil
}

func setInt(v reflect.Value, s string) error {
	value, err := strconv.ParseInt(s, 10, v.Type().Bits())
	if err != nil {
		if numErr, ok := err.(*strconv.NumError); ok {
			return numErr.Err
		}
		return err
	}
	v.SetInt(value)
	return nil
}

func setUint(v reflect.Value, s string) error {
	value, err := strconv.ParseUint(s, 10, v.Type().Bits())
	if err != nil {
		if numErr, ok := err.(*strconv.NumError); ok {
			return numErr.Err
		}
		return err
	}
	v.SetUint(value)
	return nil
}

func setFloat(v reflect.Value, s string) error {
	value, err := strconv.ParseFloat(s, v.Type().Bits())
	if err != nil {
		if numErr, ok := err.(*strconv.NumError); ok {
			return numErr.Err
		}
		return err
	}
	v.SetFloat(value)
	return nil
}

func setTime(v reflect.Value, s string, tag reflect.StructTag) error {
	layout, ok := tag.Lookup("layout")
	if !ok {
		layout = time.RFC3339
	}
	loc := time.UTC
	if l, ok := tag.Lookup("loc"); ok {
		l, err := time.LoadLocation(l)
		if err != nil {
			return err
		}
		loc = l
	}
	tm, err := time.ParseInLocation(layout, s, loc)
	if err != nil {
		if parseErr, ok := err.(*time.ParseError); ok {
			return errors.New("invalid time" + parseErr.Message)
		}
		return err
	}
	v.Set(reflect.ValueOf(tm))
	return nil
}

func setSlice(v reflect.Value, values []string, tag reflect.StructTag) error {
	l := len(values)
	slice := reflect.MakeSlice(v.Type(), l, l)
	for i, s := range values {
		err := setValue(slice.Index(i), s, tag)
		if err != nil {
			return fmt.Errorf("[%d]: %w", i, err)
		}
	}
	v.Set(slice)
	return nil
}
