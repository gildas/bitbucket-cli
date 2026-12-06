package common_test

import (
	"testing"

	"github.com/gildas/bitbucket-cli/cmd/common"
	"github.com/stretchr/testify/assert"
)

func TestCanQuoteQueryValue(t *testing.T) {
	assert.Equal(t, `"go"`, common.QuoteQueryValue("go"))
	assert.Equal(t, `""`, common.QuoteQueryValue(""))
	assert.Equal(t, `"go\""`, common.QuoteQueryValue(`go"`))
	assert.Equal(t, `"a\\b"`, common.QuoteQueryValue(`a\b`))
	assert.Equal(t, `"\\\""`, common.QuoteQueryValue(`\"`))
}
