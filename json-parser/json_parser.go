package jsonparser

import (
	"fmt"
	"personal-http-server/json-parser/lexer"
)


type Parser struct{
	input string
	LineNumber int
	lexer *lexer.Lexer
}

func NewParser(input string) *Parser{
	return &Parser{
		input: input,
		LineNumber: 0,
		lexer: lexer.NewLexer(input),
	}
}

func (parser *Parser)ParseStringToken(stringToken lexer.Token) error{
	if stringToken.Type != lexer.StringToken{
		return fmt.Errorf("Cannot parse non string token")
	}
	return nil
}
//1. Let us try to parse a key:value first
func (parser *Parser)MatchToken(token lexer.Token) error{
	switch token.Type{
	case lexer.StringToken:
	parser.ParseStringToken(token)
	default:
	return nil
	}
	return nil

}


func (parser *Parser)ValueParser() error{
	token, _, _ , err := parser.lexer.Step()

	if err != nil{
		return err
	}
	if token.Type != lexer.StringToken{
		return fmt.Errorf("Value parser accepts string value only for the meantime")
	}

	return nil
}

func (parser *Parser)KeyValueParser() error{
	err := parser.KeyParser()
	if err != nil{
		return err
	}
	err  = parser.ValueParser()
	if err != nil{
		return err
	}
	return nil
}

func (parser *Parser)KeyParser() error{
	token, _, _ , err := parser.lexer.Step()

	if err != nil{
		return err
	}

	if token.Type != lexer.StringToken{
		return fmt.Errorf("Cannot be parsed as key")
	}

	token, _, _, err = parser.lexer.Step()

	if err != nil{
		return err
	}

	if token.Type != lexer.ColonToken {
		return fmt.Errorf("Cannot be parsed as key")
	}
	return nil
}

func (parser *Parser)Parse() error{

	//iterates every line and for every line, we iteratively produce a token 
	token, _, _, err := parser.lexer.Step()
	
	if token.Type != lexer.ObjectOpenerToken{
		fmt.Printf("Token returned %+v", token)
		return fmt.Errorf("Not a valid json does not start with object opener token")
	}
	parser.KeyValueParser()

	token, _, _, err = parser.lexer.Step()
	
	if err != nil{
		return err
	}

	if token.Type != lexer.ObjectCloserToken{
		fmt.Printf("Token returned %+v", token)
		return fmt.Errorf("Not a valid json does not end with object closer token")
	}
	return nil
}
