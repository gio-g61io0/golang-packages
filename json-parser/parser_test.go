package jsonparser_test

import (
	jsonparser "personal-http-server/json-parser"
	"testing"
	"github.com/stretchr/testify/assert"
)


func TestArrayParser(t *testing.T){
	json :=`{
	"key":["Gio", "Gonzales"]
	}`
	p := jsonparser.NewParser(json)
	err := p.Parse()
	assert.NoError(t, err)
	
}
