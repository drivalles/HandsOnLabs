package ldconn

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompareVersionsPrueba(t *testing.T) {

	versionspart := []string {
		"1",
		"0",
		"2",
	}	

	result, err := versionPart(versionspart, 0)
	require.NoError(t, err)
	assert.Equal(t, result, 1, "El numero no es 1")

}
