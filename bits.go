package main

import (
	"bufio"
	"strconv"
	"strings"
	"syscall/js"
)

func binaryConv(input string) string {
	reader := strings.NewReader(input)
	
	//create scanner from reader
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanWords)

	var collect string
	for scanner.Scan() {
		val,_ := strconv.ParseInt(scanner.Text(), 2, 64)
		collect = collect + string(val)
	}
	return collect
} 

func wasmer() {
	doc := js.Global().Get("document")
	input := doc.Call("getElementById", "binInput")
	output := doc.Call("getElementById", "binOutput")

	var inFunc js.Func
	inFunc = js.FuncOf(func (this js.Value, args []js.Value) any {
		//code
		data := input.Get("value").String()
		output.Set("value", binaryConv(data))
		inFunc.Release()
		return nil
	})
	
	doc.Call("getElementById", "binSubmit").Call("addEventListener", "click", inFunc)

	select {}
}

func main() {
	wasmer()
}

