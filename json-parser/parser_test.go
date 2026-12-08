package jsonparser_test

import (
	jsonparser "personal-http-server/json-parser"
	"testing"
	"github.com/stretchr/testify/assert"
)



func TestNumericKeyValue(t *testing.T){

	json :=`{
	"key":123
	}`
	p := jsonparser.NewParser(json)
	err := p.Parse()
	assert.NoError(t, err)
}
func TestArrayParser(t *testing.T){
	json :=`{
	"key":["Gio", "Gonzales"]
	}`
	p := jsonparser.NewParser(json)
	err := p.Parse()
	assert.NoError(t, err)
	
}
func TestErrorWithCommaArrayParser(t *testing.T){
	json :=`{
	"key":["Gio", "Gonzales",]
	}`
	p := jsonparser.NewParser(json)
	err := p.Parse()
	assert.Error(t, err)
	
}

