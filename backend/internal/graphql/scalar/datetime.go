package scalar

import (
	"fmt"
	"io"
	"time"

	"github.com/99designs/gqlgen/graphql"
)

type DateTime = time.Time

func MarshalDateTime(value DateTime) graphql.Marshaler {
	return graphql.WriterFunc(func(writer io.Writer) {
		_, _ = io.WriteString(writer, fmt.Sprintf("%q", value.UTC().Format(time.RFC3339Nano)))
	})
}

func UnmarshalDateTime(value any) (DateTime, error) {
	switch typed := value.(type) {
	case string:
		parsed, err := time.Parse(time.RFC3339Nano, typed)
		if err != nil {
			return time.Time{}, err
		}
		return parsed.UTC(), nil
	default:
		return time.Time{}, fmt.Errorf("DateTime must be an RFC3339 string")
	}
}
