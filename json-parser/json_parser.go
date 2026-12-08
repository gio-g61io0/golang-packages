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
	tokens []lexer.Token
}

func NewParser(input string) *Parser{
	return &Parser{
		input: input,
		LineNumber: 0,
		lexer: lexer.NewLexer(input),
		tokens: make([]lexer.Token,0),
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

func (parser *Parser) CommaParser(token lexer.Token) error {
	if token.Type != lexer.CommaToken{
		return fmt.Errorf("Cannot parse as comma, token is not a comma token")
	}
	return nil

}
func (parser *Parser)NumericParser(token lexer.Token) error{
	if token.Type != lexer.NumericToken{
		return fmt.Errorf("Cannot parse as numeric, token is not a numeric token %+v ",token)
	}
	return nil
}

func (parser *Parser)Step() (lexer.Token, error){
	token, _, _ , err := parser.lexer.Step()
	slog.Info("#Current Token", "#Step Parser", token)
	if err != nil{
		return lexer.Token{}, err
	}
	parser.tokens = append(parser.tokens, token)
	return token, nil

}


func (parser *Parser)TokenLength() int {
	return len(parser.tokens)
}

func (parser *Parser)CurrentToken() (lexer.Token,int, error){
	if len(parser.tokens) <= 0{
		return lexer.Token{},0,fmt.Errorf("No token currently")
	}
	return parser.tokens[len(parser.tokens) - 1], len(parser.tokens), nil

}

func (parser *Parser)ParseArray() error{
	tok, _, err := parser.CurrentToken()

	if err != nil{
		return err
	}

	for {
		err = parser.ValueParser()
		if err != nil{
			return err
		}

		tok, err = parser.Step()
		if err != nil{
			return err
		}
		err = parser.CommaParser(tok)
		//The elements are done 
		if err != nil{
			break
		}
	}
	
	return nil
}

func (parser *Parser)ParseObject() error{
	return nil

}
func (parser *Parser)Parser(tokenType lexer.TokenType, token lexer.Token) error{
	if token.Type != tokenType{
		return fmt.Errorf("Token does not match to expected")
	}
	return nil
}

func (parser *Parser)ValueParser() error{
	
	tok, err := parser.Step()
	if err != nil{
		return err
	}

	switch tok.Type{
		case lexer.ArrayOpenerToken:
			err = parser.ParseArray()
			if err != nil{
			return err 
		}
	
		case lexer.StringToken:
			err := parser.ParseStringToken(tok)	
			if err != nil{
				return err
			}

		case lexer.NumericToken:
			err := parser.NumericParser(tok)	
			if err != nil{
				return err
			}
		default:
		return fmt.Errorf("Not supported json value yet! #Value: %+v", tok)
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


func (parser *Parser)ColonParser() error{
	token, err := parser.Step()

	if err != nil{
		return err
	}

	if err := parser.Parser(lexer.ColonToken, token); err != nil{
		return err
	}

	return nil
	
}


func (parser *Parser)KeyParser() error{
	token, err := parser.Step()

	if err != nil{
		return err
	}

	if token.Type != lexer.StringToken{
		return fmt.Errorf("Cannot be parsed as key")
	}

	if err := parser.ColonParser(); err != nil{
		return err
	}

	return nil
}

func (parser *Parser)Parse() error{

	//iterates every line and for every line, we iteratively produce a token 
	token, err := parser.Step()

	if err != nil{
		return err
	}
	
	//Object opener parser
	if token.Type != lexer.ObjectOpenerToken{
		fmt.Printf("Token returned %+v", token)
		return fmt.Errorf("Not a valid json does not start with object opener token")
	}

	err = parser.KeyValueParser()
	if err != nil{
		return err
	}

	//Object closer parser
	token, err = parser.Step()
	if err != nil{
		return err
	}

	currentToken,_, err := parser.CurrentToken()
	if err != nil{
		return err
	}

	slog.Info("#Current Token", "#Parse", token, "#Current Token", currentToken)
	if token.Type != lexer.ObjectCloserToken{
		fmt.Printf("Token returned %+v", token)
		return fmt.Errorf("Not a valid json does not end with object closer token")
	}
	return nil
}
