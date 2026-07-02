package pkg

import "strings"

func SetNested(m map[string]any, key string, val any) {
	parts := strings.Split(key, ".")
	for i, p := range parts {
		if i == len(parts)-1 {
			m[p] = val
		} else {
			existing, ok := m[p]
			if !ok {
				nested := map[string]any{}
				m[p] = nested
				m = nested
				continue
			}
			nested, ok := existing.(map[string]any)
			if !ok {
				nested = map[string]any{}
				m[p] = nested
			}
			m = nested
		}
	}
}

func Ptr[T any](v T) *T {
	return &v
}
