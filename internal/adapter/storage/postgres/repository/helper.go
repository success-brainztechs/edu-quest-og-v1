package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func nullString(value string) sql.NullString {
	if value == "" {
		return sql.NullString{}
	}
	return sql.NullString{
		String: value,
		Valid:  true,
	}
}

func nullUUID(value uuid.UUID) uuid.NullUUID {
	if value == uuid.Nil {
		return uuid.NullUUID{}
	}
	return uuid.NullUUID{
		UUID:  value,
		Valid: true,
	}
}
func nullFloat64(value float64) sql.NullFloat64 {
	if value == 0 {
		return sql.NullFloat64{}
	}
	return sql.NullFloat64{
		Float64: value,
		Valid:   true,
	}
}

// scanRows scans pgx.Rows into destSlice.
// destSlice must be a pointer to a slice of struct pointers (e.g. []*User).
func scanRows(rows pgx.Rows, destSlice interface{}) error {
	// Ensure destSlice is a pointer to a slice.
	destVal := reflect.ValueOf(destSlice)
	if destVal.Kind() != reflect.Ptr || destVal.Elem().Kind() != reflect.Slice {
		return errors.New("destSlice must be a pointer to a slice")
	}

	sliceVal := destVal.Elem() // The underlying slice.
	elemType := sliceVal.Type().Elem()
	// Expecting elements to be pointers to structs.
	if elemType.Kind() != reflect.Ptr || elemType.Elem().Kind() != reflect.Struct {
		return errors.New("destSlice must be a pointer to a slice of struct pointers")
	}

	// Get column names from the query result.
	fieldDescriptions := rows.FieldDescriptions()
	columns := make([]string, len(fieldDescriptions))
	for i, fd := range fieldDescriptions {
		columns[i] = string(fd.Name)
	}

	// Iterate over rows.
	for rows.Next() {
		// Create a new instance for this row.
		newVal := reflect.New(elemType.Elem()) // newVal is a pointer to the struct (e.g. *User)
		elem := newVal                         // pass the pointer so that findStructFieldByTag sees an addressable value

		// Prepare slices to hold scanned values and field references.
		values := make([]interface{}, len(columns))
		fields := make([]reflect.Value, len(columns))
		notNullFlags := make([]bool, len(columns))

		// For each column, set up a placeholder pointer and cache the struct field reference.
		for i, col := range columns {
			field, notNull := findStructFieldByTag(elem, col)
			// Debug print the field details.
			// fmt.Printf("[DEBUG] Column %q: field type=%v, IsValid=%v, CanSet=%v, notNull=%v\n", col, field.Type(), field.IsValid(), field.CanSet(), notNull)
			if !field.IsValid() || !field.CanSet() {
				// fmt.Printf("[DEBUG] Column %q: Field is not valid or cannot be set\n", col)
				// If no valid field is found, allocate a dummy placeholder.
				values[i] = new(interface{})
				fields[i] = reflect.Value{} // mark invalid
				continue
			}
			fields[i] = field
			notNullFlags[i] = notNull

			// Based on the type of the field, choose an appropriate placeholder.
			if notNull {
				ptr := reflect.New(field.Type()).Interface()
				values[i] = ptr
			} else {
				// Ensure field is a pointer. If it's not, take its address.
				if field.Kind() != reflect.Ptr {
					field = field.Addr()
				}
				// Now, field.Type() is a pointer, so we can safely call .Elem()
				underlyingType := field.Type().Elem()
				switch underlyingType.Kind() {
				case reflect.String:
					values[i] = new(sql.NullString)
				case reflect.Int64:
					values[i] = new(sql.NullInt64)
				case reflect.Float64:
					values[i] = new(sql.NullFloat64)
				default:
					// For other types, allocate a pointer to a new zero value of the underlying type.
					values[i] = reflect.New(underlyingType).Interface()
				}
			}
		}

		// fmt.Printf("[DEBUG] Scanning row into values: %v\n", values)
		// Scan the current row into our placeholder pointers.
		if err := rows.Scan(values...); err != nil {
			// fmt.Println("[DEBUG] Scan error:", err)
			return err
		}

		// fmt.Printf("[DEBUG] Scanned values: %v\n", values)

		// After scanning, assign the scanned values to the struct fields.
		for i, col := range columns {
			field := fields[i]
			notNull := notNullFlags[i]
			// If the field reference was invalid, skip.
			if !field.IsValid() || !field.CanSet() {
				fmt.Printf("[DEBUG] Column %q: Skipping assignment because field is invalid or not settable\n", col)
				continue
			}

			// Check if the scanned value is nil before wrapping it in reflect.Value.
			if values[i] == nil {
				if notNull {
					field.Set(reflect.Zero(field.Type()))
				}
				continue
			}

			// Now wrap the value in reflect.Value.
			vPtr := reflect.ValueOf(values[i])
			// If vPtr is a pointer, check if it is nil.
			if vPtr.Kind() == reflect.Ptr && vPtr.IsNil() {
				if notNull {
					field.Set(reflect.Zero(field.Type()))
				}
				continue
			}

			// Extract the scanned value.
			val := vPtr.Elem().Interface()

			// Use a type switch on the scanned value.
			switch scanned := val.(type) {
			case sql.NullString:
				// If the field type is string (non-nullable), extract the String value.
				if field.Type().Kind() == reflect.String {
					if scanned.Valid {
						field.SetString(scanned.String)
					} else {
						field.SetString("")
					}
				} else if field.Type() == reflect.TypeOf(sql.NullString{}) {
					// If the field expects a sql.NullString, assign directly.
					field.Set(reflect.ValueOf(scanned))
				} else {
					// Fallback: try to convert using the underlying string.
					field.Set(reflect.ValueOf(scanned.String).Convert(field.Type()))
				}
			case sql.NullInt64:
				if field.Type().Kind() == reflect.Int64 {
					if scanned.Valid {
						field.SetInt(scanned.Int64)
					} else {
						field.SetInt(0)
					}
				} else if field.Type() == reflect.TypeOf(sql.NullInt64{}) {
					field.Set(reflect.ValueOf(scanned))
				} else {
					field.Set(reflect.ValueOf(scanned.Int64).Convert(field.Type()))
				}
			case sql.NullFloat64:
				if field.Type().Kind() == reflect.Float64 {
					if scanned.Valid {
						field.SetFloat(scanned.Float64)
					} else {
						field.SetFloat(0.0)
					}
				} else if field.Type() == reflect.TypeOf(sql.NullFloat64{}) {
					field.Set(reflect.ValueOf(scanned))
				} else {
					field.Set(reflect.ValueOf(scanned.Float64).Convert(field.Type()))
				}
			default:
				// Otherwise, convert the scanned value to the field’s type and assign it.
				field.Set(reflect.ValueOf(val).Convert(field.Type()))
			}
		}

		// Append the populated instance to the destination slice.
		sliceVal.Set(reflect.Append(sliceVal, elem))
	}

	return rows.Err()
}

// findStructFieldByTag searches v (a struct or pointer to struct) for a field with a `db` tag
// matching the given column name. It returns a reflect.Value that is appropriate for scanning
// and a boolean indicating whether the field is marked "notnull" (or "not null").
// For notnull fields, the returned value is the underlying (non‑pointer) field.
// For nullable fields, the returned value is guaranteed to be a pointer (e.g. *string, *uint64, etc.).
func findStructFieldByTag(v reflect.Value, col string) (reflect.Value, bool) {
	// Debug: print initial value and addressability.
	// fmt.Printf("[DEBUG] findStructFieldByTag: initial v type=%s, CanAddr=%v\n", v.Type(), v.CanAddr())

	// Dereference pointer v if needed.
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			// fmt.Println("[DEBUG] Passed in nil pointer for v")
			return reflect.Value{}, false
		}
		v = v.Elem()
	}
	// fmt.Printf("[DEBUG] After dereference: v type=%s, CanAddr=%v\n", v.Type(), v.CanAddr())

	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		fieldStruct := t.Field(i)
		// Skip unexported fields.
		if fieldStruct.PkgPath != "" {
			continue
		}

		dbTag := fieldStruct.Tag.Get("db")
		// If no db tag is defined, and the field is embedded, search recursively.
		if dbTag == "" {
			if fieldStruct.Anonymous {
				embedded := v.Field(i)
				// fmt.Printf("[DEBUG] Checking anonymous field: %s (type=%s, CanAddr=%v)\n", fieldStruct.Name, embedded.Type(), embedded.CanAddr())
				if foundField, notNull := findStructFieldByTag(embedded, col); foundField.IsValid() {
					return foundField, notNull
				}
			}
			continue
		}

		// Split the tag parts. The first part is the column name.
		tagParts := strings.Split(dbTag, ",")
		columnName := strings.TrimSpace(tagParts[0])
		// Determine if the field is marked as not null.
		notNull := contains(tagParts[1:], "notnull", "not null")

		if columnName == col {
			return v.Field(i), notNull
		}
	}

	// No matching field found.
	fmt.Printf("[DEBUG] No matching field found for column %q\n", col)
	return reflect.Value{}, false
}

// contains checks if a slice of strings contains a specific string.
func contains(slice []string, items ...string) bool {
	// Build a map of normalized candidate items.
	// Normalization here converts to lower-case and trims spaces.
	candMap := make(map[string]bool, len(items))
	for _, item := range items {
		norm := strings.ToLower(strings.TrimSpace(item))
		candMap[norm] = true
	}

	// Iterate over the slice, normalize each element, and check if it's in the map.
	for _, s := range slice {
		normS := strings.ToLower(strings.TrimSpace(s))
		if _, ok := candMap[normS]; ok {
			return true
		}
	}

	return false
}
