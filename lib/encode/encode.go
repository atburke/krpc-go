// Package encode provides methods to convert values to and from kRPC's protobuf format.
package encode

import (
	"fmt"
	"math"
	"reflect"

	"github.com/atburke/krpc-go/lib/service"
	"github.com/atburke/krpc-go/types"
	"github.com/ztrue/tracerr"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
)

// isEmptyStruct checks if a type represents an empty struct.
func isEmptyStruct(t reflect.Type) bool {
	return t.Kind() == reflect.Struct && t.NumField() == 0
}

// Marshal encodes a type in kRPC's protobuf format.
func Marshal(m interface{}) ([]byte, error) {
	var err error
	var b []byte

	switch v := m.(type) {
	// Special types
	case proto.Message:
		b, err = proto.Marshal(v)
	case service.Class:
		b, err = Marshal(v.ID())
	case service.Enum:
		b, err = Marshal(v.Value())

	// Varints (using protowire)
	case int32:
		b = protowire.AppendVarint(b, protowire.EncodeZigZag(int64(v)))
	case int64:
		b = protowire.AppendVarint(b, protowire.EncodeZigZag(v))
	case uint32:
		b = protowire.AppendVarint(b, uint64(v))
	case uint64:
		b = protowire.AppendVarint(b, v)
	case bool:
		var u uint64
		if v {
			u = 1
		}
		b = protowire.AppendVarint(b, u)

	// Floats (using protowire)
	case float32:
		b = protowire.AppendFixed32(b, math.Float32bits(v))
	case float64:
		b = protowire.AppendFixed64(b, math.Float64bits(v))

	// Strings and bytes (using protowire length-prefixed bytes pattern)
	case string:
		b = protowire.AppendString(b, v)
	case []byte:
		b = protowire.AppendBytes(b, v)
	}

	if err != nil {
		return nil, tracerr.Wrap(err)
	}
	if len(b) > 0 {
		return b, nil
	}

	// We have to use reflection for collections.
	value := reflect.ValueOf(m)
	mType := reflect.TypeOf(m)
	switch mType.Kind() {
	case reflect.Slice:
		var list types.List
		for i := 0; i < value.Len(); i++ {
			bb, err := Marshal(value.Index(i).Interface())
			if err != nil {
				return nil, tracerr.Wrap(err)
			}
			list.Items = append(list.Items, bb)
		}
		b, err = proto.Marshal(&list)
	case reflect.Map:
		elemType := mType.Elem()
		// m is a Set (has value type struct{})
		if isEmptyStruct(elemType) {
			var set types.Set
			iter := value.MapRange()
			for iter.Next() {
				itemBytes, err := Marshal(iter.Key().Interface())
				if err != nil {
					return nil, tracerr.Wrap(err)
				}
				set.Items = append(set.Items, itemBytes)
			}
			b, err = proto.Marshal(&set)
			// m is a Dictionary
		} else {
			var dict types.Dictionary
			iter := value.MapRange()
			for iter.Next() {
				keyBytes, err := Marshal(iter.Key().Interface())
				if err != nil {
					return nil, tracerr.Wrap(err)
				}
				valueBytes, err := Marshal(iter.Value().Interface())
				if err != nil {
					return nil, tracerr.Wrap(err)
				}
				dict.Entries = append(dict.Entries, &types.DictionaryEntry{
					Key:   keyBytes,
					Value: valueBytes,
				})
			}
			b, err = proto.Marshal(&dict)
		}
		// Assume it's a Tuple
	case reflect.Struct:
		fmt.Println(mType.String())
		var tuple types.Tuple
		for i := 0; i < mType.NumField(); i++ {
			fieldBytes, err := Marshal(value.Field(i).Interface())
			if err != nil {
				return nil, tracerr.Wrap(err)
			}
			tuple.Items = append(tuple.Items, fieldBytes)
		}
		b, err = proto.Marshal(&tuple)
	case reflect.Pointer:
		if mType.Elem().Kind() != reflect.Pointer {
			b, err := Marshal(value.Elem().Interface())
			return b, tracerr.Wrap(err)
		}
		fallthrough
	default:
		return nil, tracerr.Errorf("Unsupported type: %v", reflect.TypeOf(m))
	}

	return b, tracerr.Wrap(err)
}

// Unmarshal decodes kRPC's protobuf data into a pointer target.
func Unmarshal(b []byte, m interface{}) error {
	v := reflect.ValueOf(m)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return tracerr.Errorf("unmarshal target must be a non-nil pointer, got %T", m)
	}

	target := v.Elem()
	targetType := target.Type()

	// Handle specialized types first
	if msg, ok := m.(proto.Message); ok {
		return tracerr.Wrap(proto.Unmarshal(b, msg))
	}

	switch targetType.Kind() {
	// Varints
	case reflect.Int32:
		val, n := protowire.ConsumeVarint(b)
		if n < 0 {
			return tracerr.Wrap(protowire.ParseError(n))
		}
		target.SetInt(protowire.DecodeZigZag(val))

	case reflect.Int64:
		val, n := protowire.ConsumeVarint(b)
		if n < 0 {
			return tracerr.Wrap(protowire.ParseError(n))
		}
		target.SetInt(protowire.DecodeZigZag(val))

	case reflect.Uint32:
		val, n := protowire.ConsumeVarint(b)
		if n < 0 {
			return tracerr.Wrap(protowire.ParseError(n))
		}
		target.SetUint(val)

	case reflect.Uint64:
		val, n := protowire.ConsumeVarint(b)
		if n < 0 {
			return tracerr.Wrap(protowire.ParseError(n))
		}
		target.SetUint(val)

	case reflect.Bool:
		val, n := protowire.ConsumeVarint(b)
		if n < 0 {
			return tracerr.Wrap(protowire.ParseError(n))
		}
		target.SetBool(val != 0)

	// Floats
	case reflect.Float32:
		val, n := protowire.ConsumeFixed32(b)
		if n < 0 {
			return tracerr.Wrap(protowire.ParseError(n))
		}
		target.SetFloat(float64(math.Float32frombits(val)))

	case reflect.Float64:
		val, n := protowire.ConsumeFixed64(b)
		if n < 0 {
			return tracerr.Wrap(protowire.ParseError(n))
		}
		target.SetFloat(math.Float64frombits(val))

	// Strings and raw bytes
	case reflect.String:
		val, n := protowire.ConsumeString(b)
		if n < 0 {
			return tracerr.Wrap(protowire.ParseError(n))
		}
		target.SetString(val)

	case reflect.Slice:
		// If it's a native raw byte array ([]byte)
		if targetType.Elem().Kind() == reflect.Uint8 {
			val, n := protowire.ConsumeBytes(b)
			if n < 0 {
				return tracerr.Wrap(protowire.ParseError(n))
			}
			target.SetBytes(val)
			return nil
		}

		// Otherwise, it's a custom List collection packed inside a types.List wrapper
		var list types.List
		if err := proto.Unmarshal(b, &list); err != nil {
			return tracerr.Wrap(err)
		}
		slice := reflect.MakeSlice(targetType, len(list.Items), len(list.Items))
		for i, itemBytes := range list.Items {
			elemPtr := reflect.New(targetType.Elem())
			if err := Unmarshal(itemBytes, elemPtr.Interface()); err != nil {
				return tracerr.Wrap(err)
			}
			slice.Index(i).Set(elemPtr.Elem())
		}
		target.Set(slice)

	// Maps (Sets and Dictionaries)
	case reflect.Map:
		target.Set(reflect.MakeMap(targetType))
		elemType := targetType.Elem()

		if isEmptyStruct(elemType) { // Set structure
			var set types.Set
			if err := proto.Unmarshal(b, &set); err != nil {
				return tracerr.Wrap(err)
			}
			for _, itemBytes := range set.Items {
				keyPtr := reflect.New(targetType.Key())
				if err := Unmarshal(itemBytes, keyPtr.Interface()); err != nil {
					return tracerr.Wrap(err)
				}
				target.SetMapIndex(keyPtr.Elem(), reflect.ValueOf(struct{}{}))
			}
		} else { // Dictionary structure
			var dict types.Dictionary
			if err := proto.Unmarshal(b, &dict); err != nil {
				return tracerr.Wrap(err)
			}
			for _, entry := range dict.Entries {
				keyPtr := reflect.New(targetType.Key())
				if err := Unmarshal(entry.Key, keyPtr.Interface()); err != nil {
					return tracerr.Wrap(err)
				}
				valPtr := reflect.New(elemType)
				if err := Unmarshal(entry.Value, valPtr.Interface()); err != nil {
					return tracerr.Wrap(err)
				}
				target.SetMapIndex(keyPtr.Elem(), valPtr.Elem())
			}
		}

	// Tuples / Custom Structs
	case reflect.Struct:
		var tuple types.Tuple
		if err := proto.Unmarshal(b, &tuple); err != nil {
			return tracerr.Wrap(err)
		}
		if len(tuple.Items) < target.NumField() {
			return tracerr.Errorf("tuple length mismatch: expected %d fields, got %d", target.NumField(), len(tuple.Items))
		}
		for i := 0; i < target.NumField(); i++ {
			fieldPtr := target.Field(i).Addr()
			if err := Unmarshal(tuple.Items[i], fieldPtr.Interface()); err != nil {
				return tracerr.Wrap(err)
			}
		}

	default:
		return tracerr.Errorf("Unsupported unmarshal target type: %v", targetType)
	}

	return nil
}
