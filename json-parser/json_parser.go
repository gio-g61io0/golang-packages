package jsonparser

import (
	"fmt"
	"log/slog"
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

func (parser *Parser)NumericParser(token lexer.Token) error{
	if token.Type != lexer.NumericToken{
		return fmt.Errorf("Cannot parse as numeric, token is not a numeric token")
	}

	return nil
}



func (parser *Parser)LoopUntil(tokenVariant lexer.TokenType, suffixChecker func() (bool, error)) error{
	for {
		token, _, _ , err := parser.lexer.Step()

		if err != nil{
			return err
		}

		if token.Type == lexer.ArrayCloserToken{
			break
		}

		//Return error here?
		if token.Type != tokenVariant{
			slog.Error("An array should contain the same element", "#Element Token Type", tokenVariant, "#Lexed Token Type", token.Type)
			return fmt.Errorf("An array should contain the same element")
		}

		stop, err := suffixChecker()
		if stop {
			break
		}
		if err != nil{
			return err
		}

	}
	return nil
}
/*
1. Consume the open square bracket
2. Consume the first element and check the token type of the first element
3. Use the token type of the first element for validation of each token
4. Loop until 
*/
/*
1. Store tokens into the array until closing bracket is found
2. Check every element and see start parsing there
3. How about if elements will be objects?

*/

/*How to parse an array v2?
1. Store all of the tokens
2. Bracket token, stop storing tokens and parse object
*/

func (parser *Parser)ParseObject() error{
	return nil

}

func (parser *Parser)ArrayParserWithArray() error{
	tokens  := make([]lexer.Token, 0)
	
	for {
		token, _, _ , err := parser.lexer.Step() // This will consume an element first
		if err != nil{
			return err
		}
		switch token.Type{
			case lexer.ArrayCloserToken:
				tokens = append(tokens, token)
				break
			case lexer.ObjectOpenerToken:
				err := parser.ParseObject()
				if err != nil{
					return err 
				}
			default:
				tokens = append(tokens, token)
		}
	}
	return nil
}

func (parser *Parser)Parser(tokenType lexer.TokenType) error{
	token, _, _ , err := parser.lexer.Step()
	
	if err != nil{
		return err
	}

	if token.Type != tokenType{
		return fmt.Errorf("Token does not match to expected")
	}
	return nil
}
	


func (parser *Parser)ValueParser() error{
	token, _, _ , err := parser.lexer.Step()

	if err != nil{
		return err
	}

	switch token.Type{
		case lexer.ArrayOpenerToken:
			if err = parser.ArrayParserWithArray(); err != nil{
			return err
		}
		default:
			return fmt.Errorf("Not supported json value yet!")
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

	token, _, _ , err := parser.lexer.Step()
	if token.Type != lexer.CommaToken {
		return fmt.Errorf("Key value pair should end with a comma")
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

	err = parser.KeyValueParser()
	if err != nil{
		return err
	}
	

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
