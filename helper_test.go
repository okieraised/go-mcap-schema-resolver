package schema_resolver

import (
	"fmt"
	"testing"
)

func TestStripArraySuffix(t *testing.T) {
	fmt.Println(stripArraySuffix("int32[]"))
	fmt.Println(stripArraySuffix("FloatingPointRange[<=1]"))
	fmt.Println(stripArraySuffix("string[]"))
}
