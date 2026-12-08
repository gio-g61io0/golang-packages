package main

import (
	"context"
	"fmt"
	// "go/parser"
	// "go/token"
	"log/slog"
	// jsonparser "personal-http-server/json-parser"
	"personal-http-server/json-parser/lexer"
	"time"
)


func main(){


	jsonString := `{"name":"Gio",
	"Age": 12,
	"hobbies":["skateboarding", "surfing", "jogging", "drumming", "programming", "problem solving"],
	"address1234": "This is an address at San Vicente, Butuan City",
	"friends":
	[
		{
		"name":"Cj",
		"Age": 12,
		"hobbies":["skateboarding", "surfing", "jogging", "drumming", "programming", "problem solving"],
		"address1234": "This is an address at San Vicente, Butuan City",
		},
		{
		"name":"RC",
		"Age": 12,
		"hobbies":["skateboarding", "surfing", "jogging", "drumming", "programming", "problem solving"],
		"address1234": "This is an address at San Vicente, Butuan City",
		},
		{
		"name":"Sean",
		"Age": 12,
		"hobbies":["skateboarding", "surfing", "jogging", "drumming", "programming", "problem solving"],
		"address1234": "This is an address at San Vicente, Butuan City",
		},
		{
		"name":"Errol",
		"Age": 12,
		"hobbies":["skateboarding", "surfing", "jogging", "drumming", "programming", "problem solving"],
		"address1234": "This is an address at San Vicente, Butuan City",
		},
	],
	"lover":{
		"name":"Mary Soliva",
		"Age": 12,
		"hobbies":["drawing", "surfing", "jogging", "stitching", "teaching", "problem solving"],
		"address1234": "This is an address at San Vicente, Butuan City",
		}
	}
	`

	// ctx, cancel := context.WithTimeout(context.Background(), time.Second * 13)
	// defer cancel()
	// TestContext(ctx)
	// fmt.Printf("Json string %s", jsonString)

	lex := lexer.NewLexer(jsonString)
	token, _, _, err := lex.Step()

	for {
		slog.Info("tokenLexed", "#Main", token)
		token, _, _, err = lex.Step()
		if err != nil{
			slog.Error("Error Lexer Step", "#Main", err)
			return
		}
	}
	
	// if parser := jsonparser.NewParser(jsonString); parser != nil{
	// 	err := parser.Parse()
	// 	if err != nil{
	// 		slog.Error("Something went wrong parsing input json string", "Error", err)
	// 	}
	// }
}

func TestContext(ctx context.Context){
	seconds := 5
	for {
		select{
		case <- time.After(time.Second * 5):
		fmt.Printf("The context is not cancelled after %d seconds\n", seconds)
		seconds += 5
		case <- ctx.Done():
		fmt.Printf("The context is cancelled after %d seconds\n", seconds)
		return
		}
	}
}
