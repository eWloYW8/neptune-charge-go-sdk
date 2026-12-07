package neptune

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

var rawMessageType = reflect.TypeOf(json.RawMessage(nil))

// decodeJSON unmarshals JSON into out, coercing scalar values when the server
// returns a different scalar type than the struct field (for example a phone
// number that arrives as a number instead of a string).
func decodeJSON(raw []byte, out any) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if err := json.Unmarshal(trimmed, out); err == nil {
		return nil
	}
	v := reflect.ValueOf(out)
	if v.Kind() != reflect.Ptr || v.IsNil() {
		return fmt.Errorf("neptune: decode target must be a non-nil pointer")
	}
	return coerceValue(v.Elem(), trimmed)
}

func coerceValue(dst reflect.Value, raw []byte) error {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return nil
	}
	if dst.Type() == rawMessageType {
		dst.SetBytes(append([]byte(nil), raw...))
		return nil
	}
	if !dst.CanSet() {
		return nil
	}
	switch dst.Kind() {
	case reflect.String:
		if raw[0] == '"' {
			var s string
			if err := json.Unmarshal(raw, &s); err != nil {
				return err
			}
			dst.SetString(s)
			return nil
		}
		dst.SetString(string(raw))
		return nil

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if raw[0] == '"' {
			var s string
			if err := json.Unmarshal(raw, &s); err != nil {
				return err
			}
			if s == "" {
				dst.SetInt(0)
				return nil
			}
			v, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
			if err != nil {
				f, ferr := strconv.ParseFloat(strings.TrimSpace(s), 64)
				if ferr != nil {
					return err
				}
				v = int64(f)
			}
			dst.SetInt(v)
			return nil
		}
		var n json.Number
		if err := json.Unmarshal(raw, &n); err != nil {
			return err
		}
		if i, err := n.Int64(); err == nil {
			dst.SetInt(i)
			return nil
		}
		f, err := n.Float64()
		if err != nil {
			return err
		}
		dst.SetInt(int64(f))
		return nil

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		var i int64
		if raw[0] == '"' {
			var s string
			if err := json.Unmarshal(raw, &s); err != nil {
				return err
			}
			if s == "" {
				return nil
			}
			v, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
			if err != nil {
				return err
			}
			i = v
		} else {
			var n json.Number
			if err := json.Unmarshal(raw, &n); err != nil {
				return err
			}
			v, err := n.Int64()
			if err != nil {
				return err
			}
			i = v
		}
		dst.SetUint(uint64(i))
		return nil

	case reflect.Float32, reflect.Float64:
		if raw[0] == '"' {
			var s string
			if err := json.Unmarshal(raw, &s); err != nil {
				return err
			}
			if strings.TrimSpace(s) == "" {
				dst.SetFloat(0)
				return nil
			}
			f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
			if err != nil {
				return err
			}
			dst.SetFloat(f)
			return nil
		}
		var n json.Number
		if err := json.Unmarshal(raw, &n); err != nil {
			return err
		}
		f, err := n.Float64()
		if err != nil {
			return err
		}
		dst.SetFloat(f)
		return nil

	case reflect.Bool:
		var b bool
		if raw[0] == '"' {
			var s string
			if err := json.Unmarshal(raw, &s); err != nil {
				return err
			}
			s = strings.TrimSpace(s)
			b = s == "true" || s == "1"
			dst.SetBool(b)
			return nil
		}
		if err := json.Unmarshal(raw, &b); err != nil {
			var n int
			if err2 := json.Unmarshal(raw, &n); err2 != nil {
				return err
			}
			b = n != 0
		}
		dst.SetBool(b)
		return nil

	case reflect.Ptr:
		if dst.IsNil() {
			dst.Set(reflect.New(dst.Type().Elem()))
		}
		return coerceValue(dst.Elem(), raw)

	case reflect.Struct:
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(raw, &fields); err != nil {
			return err
		}
		t := dst.Type()
		for i := 0; i < t.NumField(); i++ {
			sf := t.Field(i)
			if sf.PkgPath != "" {
				continue
			}
			name := sf.Name
			if tag, ok := sf.Tag.Lookup("json"); ok {
				parts := strings.Split(tag, ",")
				if parts[0] == "-" {
					continue
				}
				if parts[0] != "" {
					name = parts[0]
				}
			}
			rv, ok := fields[name]
			if !ok {
				continue
			}
			if err := coerceValue(dst.Field(i), rv); err != nil {
				return err
			}
		}
		return nil

	case reflect.Slice:
		if dst.Type().Elem().Kind() == reflect.Uint8 {
			return json.Unmarshal(raw, dst.Addr().Interface())
		}
		var items []json.RawMessage
		if err := json.Unmarshal(raw, &items); err != nil {
			// Some endpoints return a single object where a list is expected.
			if raw[0] == '{' {
				items = []json.RawMessage{append([]byte(nil), raw...)}
			} else {
				return err
			}
		}
		out := reflect.MakeSlice(dst.Type(), len(items), len(items))
		for i, item := range items {
			if err := coerceValue(out.Index(i), item); err != nil {
				return err
			}
		}
		dst.Set(out)
		return nil

	case reflect.Map:
		var entries map[string]json.RawMessage
		if err := json.Unmarshal(raw, &entries); err != nil {
			return err
		}
		out := reflect.MakeMapWithSize(dst.Type(), len(entries))
		for k, v := range entries {
			elem := reflect.New(dst.Type().Elem()).Elem()
			if err := coerceValue(elem, v); err != nil {
				return err
			}
			out.SetMapIndex(reflect.ValueOf(k).Convert(dst.Type().Key()), elem)
		}
		dst.Set(out)
		return nil

	case reflect.Interface:
		return json.Unmarshal(raw, dst.Addr().Interface())
	}
	return json.Unmarshal(raw, dst.Addr().Interface())
}
