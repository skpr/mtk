package envar

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetInt32WithFallback(t *testing.T) {
	assert.Equal(t, int32(3306), GetInt32WithFallback(3306, "MTK_TEST_PORT"))

	t.Setenv("MTK_TEST_PORT", "3307")
	assert.Equal(t, int32(3307), GetInt32WithFallback(3306, "MTK_TEST_PORT"))

	t.Setenv("MTK_TEST_PORT", "2147483648")
	assert.Panics(t, func() { GetInt32WithFallback(3306, "MTK_TEST_PORT") })
}
