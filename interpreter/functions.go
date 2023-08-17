// Function handling and built-in functions for littlelang interpreter

package interpreter

import (
	"fmt"
	"io/ioutil"
	"sort"
	"strconv"
	"strings"
	"os"
	"math"
	"os/exec"
	"bufio"
	"path/filepath"
	"uwuscript/parser"
	. "uwuscript/tokenizer"
)

import "github.com/mattn/go-colorable"

type functionType interface {
	call(interp *interpreter, pos Position, args []Value) Value
	name() string
}

type userFunction struct {
	Name       string
	Parameters []string
	Ellipsis   bool
	Body       parser.Block
	Closure    map[string]Value
}

func removeExtension(fileName string) string {
	extension := filepath.Ext(fileName)
	return fileName[0 : len(fileName)-len(extension)]
}

func ensureNumArgs(pos Position, name string, args []Value, required int) {
	if len(args) != required {
		plural := ""
		if required != 1 {
			plural = "s"
		}
		panic(typeError(pos, "%s() requires %d arg%s, got %d", name, required, plural, len(args)))
	}
}

func (f *userFunction) call(interp *interpreter, pos Position, args []Value) Value {
	if f.Ellipsis {
		ellipsisArgs := args[len(f.Parameters)-1:]
		newArgs := make([]Value, 0, len(f.Parameters)+1)
		newArgs = append(newArgs, args[:len(f.Parameters)-1]...)
		args = append(newArgs, Value(&ellipsisArgs))
	}
	ensureNumArgs(pos, f.Name, args, len(f.Parameters))
	interp.pushScope(f.Closure)
	defer interp.popScope()
	interp.pushScope(make(map[string]Value))
	defer interp.popScope()
	for i, arg := range args {
		interp.assign(f.Parameters[i], arg)
	}
	interp.stats.UserCalls++
	interp.executeBlock(f.Body)
	return Value(nil)
}

func (f *userFunction) name() string {
	if f.Name == "" {
		return "<func>"
	}
	return fmt.Sprintf("<func %s>", f.Name)
}

type builtinFunction struct {
	Key      string
	Name     string
	Function func(interp *interpreter, pos Position, args []Value) Value
}

func (f builtinFunction) call(interp *interpreter, pos Position, args []Value) Value {
	interp.stats.BuiltinCalls++
	return f.Function(interp, pos, args)
}

func (f builtinFunction) name() string {
	return fmt.Sprintf("<builtin %s>", f.Name)
}

var builtins =  []builtinFunction {
	{"_", "append",   appendFunc},
	{"_", "args",     argsFunc},
	{"_", "char",     charFunc},
	{"_", "exit",     exitFunc},
	{"_", "find",     findFunc},
	{"_", "int",      intFunc},
	{"_", "float",    floatFunc},
	{"_", "bool",     boolFunc},
	{"_", "join",     joinFunc},
	{"_", "len",      lenFunc},
	{"_", "lower",    lowerFunc},
	{"_", "printC",   printCFunc},
	{"_", "printCln", printClnFunc},
	{"_", "println",  printlnFunc},
	{"_", "print",    printFunc},
	{"_", "readline", readlineFunc},
	{"_", "range",    rangeFunc},
	{"_", "rune",     runeFunc},
	{"_", "slice",    sliceFunc},
	{"_", "sort",     sortFunc},
	{"_", "split",    splitFunc},
	{"_", "string",   stringFunc},
	{"_", "type",     typeFunc},
	{"_", "upper",    upperFunc},
	
	{"exec", "run",  execRunFunc},
	
    {"fs", "readFile",   readFileFunc},
	{"fs", "readDir",    readDirFunc},
	{"fs", "exists",     existsFunc},
    {"fs", "isDir",      isDirFunc},
    {"fs", "writeFile",  writeFileFunc},
    {"fs", "appendFile", appendFileFunc},
    {"fs", "makeDir",    makeDirAllFunc},
    {"fs", "remove",     removeFunc},
    {"fs", "removeAll",  removeAllFunc},
	
    {"math", "abs",      mathAbsFunc},
    {"math", "sqrt",     mathSqrtFunc},
    {"math", "min",      mathMinFunc},
    {"math", "max",      mathMaxFunc},
    {"math", "sin",      mathSinFunc},
    {"math", "cos",      mathCosFunc},
    {"math", "tan",      mathTanFunc},
    {"math", "asin",     mathASinFunc},
    {"math", "acos",     mathACosFunc},
    {"math", "atan",     mathATanFunc},
    {"math", "pow",      mathPowFunc},
}


func mathPowFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) != 2 {
		panic(typeError(pos, "math.pow() requires 2 args, got %d", len(args)))
	}
	
	A, B := 0.0, 0.0
	
	switch arg0 := args[0].(type) {
		case int:
			A = float64(arg0)
		case float64:
			A = arg0
		default :
			panic(typeError(pos, "Invalid number type!"))
	}
	switch arg1 := args[1].(type) {
		case int:
			B = float64(arg1)
		case float64:
			B = arg1
		default :
			panic(typeError(pos, "Invalid number type!"))
	}
	
	return math.Pow(A, B)
}

func mathTanFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) != 1 {
		panic(typeError(pos, "math.tan() requires only 1 arg, got %d", len(args)))
	}
	
	switch arg := args[0].(type) {
		case int:
			return Value(int(math.Tan(float64(arg))))
		case float64:
			return Value(math.Tan(arg))
		default:
			return Value(nil) 
	}
}

func mathCosFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) != 1 {
		panic(typeError(pos, "math.cos() requires only 1 arg, got %d", len(args)))
	}
	
	switch arg := args[0].(type) {
		case int:
			return Value(int(math.Cos(float64(arg))))
		case float64:
			return Value(math.Cos(arg))
		default:
			return Value(nil) 
	}
}

func mathSinFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) != 1 {
		panic(typeError(pos, "math.sin() requires only 1 arg, got %d", len(args)))
	}
	
	switch arg := args[0].(type) {
		case int:
			return Value(int(math.Sin(float64(arg))))
		case float64:
			return Value(math.Sin(arg))
		default:
			return Value(nil) 
	}
}



func mathATanFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) != 1 {
		panic(typeError(pos, "math.atan() requires only 1 arg, got %d", len(args)))
	}
	
	switch arg := args[0].(type) {
		case int:
			return Value(int(math.Atan(float64(arg))))
		case float64:
			return Value(math.Atan(arg))
		default:
			return Value(nil) 
	}
}

func mathACosFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) != 1 {
		panic(typeError(pos, "math.acos() requires only 1 arg, got %d", len(args)))
	}
	
	switch arg := args[0].(type) {
		case int:
			return Value(int(math.Acos(float64(arg))))
		case float64:
			return Value(math.Acos(arg))
		default:
			return Value(nil) 
	}
}

func mathASinFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) != 1 {
		panic(typeError(pos, "math.asin() requires only 1 arg, got %d", len(args)))
	}
	
	switch arg := args[0].(type) {
		case int:
			return Value(int(math.Asin(float64(arg))))
		case float64:
			return Value(math.Asin(arg))
		default:
			return Value(nil) 
	}
}

func mathMaxFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) != 2 {
		panic(typeError(pos, "math.max() requires 2 args, got %d", len(args)))
	}
	
	A, B := 0.0, 0.0
	
	switch arg0 := args[0].(type) {
		case int:
			A = float64(arg0)
		case float64:
			A = arg0
		default :
			panic(typeError(pos, "Invalid number type!"))
	}
	switch arg1 := args[1].(type) {
		case int:
			B = float64(arg1)
		case float64:
			B = arg1
		default :
			panic(typeError(pos, "Invalid number type!"))
	}
	
	return math.Max(A, B)
}

func mathMinFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) != 2 {
		panic(typeError(pos, "math.min() requires 2 args, got %d", len(args)))
	}
	
	A, B := 0.0, 0.0
	
	switch arg0 := args[0].(type) {
		case int:
			A = float64(arg0)
		case float64:
			A = arg0
		default :
			panic(typeError(pos, "Invalid number type!"))
	}
	switch arg1 := args[1].(type) {
		case int:
			B = float64(arg1)
		case float64:
			B = arg1
		default :
			panic(typeError(pos, "Invalid number type!"))
	}
	
	return math.Min(A, B)
}

func mathAbsFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) != 1 {
		panic(typeError(pos, "math.abs() requires only 1 arg, got %d", len(args)))
	}
	
	switch arg := args[0].(type) {
		case int:
			return Value(int(math.Abs(float64(arg))))
		case float64:
			return Value(math.Abs(arg))
		default:
			return Value(nil) 
	}
}


func mathSqrtFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) != 1 {
		panic(typeError(pos, "math.sqrt() requires only 1 arg, got %d", len(args)))
	}
	
	switch arg := args[0].(type) {
		case int:
			return Value(int(math.Sqrt(float64(arg))))
		case float64:
			return Value(math.Sqrt(arg))
		default:
			return Value(nil) 
	}
}

// func kitFunc(interp *interpreter, pos Position, args []Value) Value {
	// g := make(map[string]Value)
	// g["k"] = Value(builtinFunction{"_", "kit",   kitFunc})
	// return Value(g)
// }

func execRunFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) <= 0 {
		panic(typeError(pos, "exists() requires at least 1 arg, got %d", len(args)))
	}
	
	cmd_args := []string{}

	for i := 1; i < len(args); i ++ {
		cmd_args = append(cmd_args, args[i].(string))
	}
	
	command := exec.Command(args[0].(string), cmd_args...)

	// Run the command and capture output
	output, err := command.CombinedOutput()
	if err != nil {
		return Value(nil)
	}
	
	return Value(string(output))
	
}

func appendFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) < 1 {
		panic(typeError(pos, "append() requires at least 1 arg, got %d", len(args)))
	}
	if list, ok := args[0].(*[]Value); ok {
		*list = append(*list, args[1:]...)
		return Value(nil)
	}
	panic(typeError(pos, "append() requires first argument to be list"))
}

func stringsToList(strings []string) Value {
	values := make([]Value, len(strings))
	for i, s := range strings {
		values[i] = s
	}
	return Value(&values)
}

func argsFunc(interp *interpreter, pos Position, args []Value) Value {
	ensureNumArgs(pos, "args", args, 0)
	return stringsToList(interp.args)
}

func charFunc(interp *interpreter, pos Position, args []Value) Value {
	ensureNumArgs(pos, "char", args, 1)
	if code, ok := args[0].(int); ok {
		return string(code)
	}
	panic(typeError(pos, "char() requires an int, not %s", typeName(args[0])))
}

func exitFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) > 1 {
		panic(typeError(pos, "exit() requires 0 or 1 args, got %d", len(args)))
	}
	code := 0
	if len(args) > 0 {
		arg, ok := args[0].(int)
		if !ok {
			panic(typeError(pos, "exit() requires an int, not %s", typeName(args[0])))
		}
		code = arg
	}
	interp.exit(code)
	return Value(nil)
}

func findFunc(interp *interpreter, pos Position, args []Value) Value {
	ensureNumArgs(pos, "find", args, 2)
	switch haystack := args[0].(type) {
		case string:
			if needle, ok := args[1].(string); ok {
				return Value(strings.Index(haystack, needle))
			}
			panic(typeError(pos, "find() on str requires second argument to be a string"))
		case *[]Value:
			needle := args[1]
			for i, v := range *haystack {
				if evalEqual(pos, needle, v).(bool) {
					return Value(i)
				}
			}
			return Value(-1)
		default:
			panic(typeError(pos, "find() requires first argument to be a str or list"))
	}
}


func boolFunc(interp *interpreter, pos Position, args []Value) Value {
	ensureNumArgs(pos, "bool", args, 1)
	switch arg := args[0].(type) {
		case int:
			if arg == 0 {
				return Value(false)
			}
			return Value(true)
		case string:
			if arg == "true" {
				return Value(true)
			}
			return Value(false)
		default:
			return Value(nil)
	}
}


func floatFunc(interp *interpreter, pos Position, args []Value) Value {
	ensureNumArgs(pos, "float", args, 1)
	switch arg := args[0].(type) {
		case float64:
			return args[0]
		case int:
			return Value(float64(arg))
		case string:
			i, err := strconv.ParseFloat(arg, 64)
			if err != nil {
				return Value(nil)
			}
			return Value(i)
		default:
			return Value(nil)
	}
}


func intFunc(interp *interpreter, pos Position, args []Value) Value {
	ensureNumArgs(pos, "int", args, 1)
	switch arg := args[0].(type) {
		case int:
			return args[0]
		case float64:
			return Value(int(arg))
		case string:
			i, err := strconv.Atoi(arg)
			if err != nil {
				return Value(nil)
			}
			return Value(i)
		default:
			return Value(nil)
	}
}

func joinFunc(interp *interpreter, pos Position, args []Value) Value {
	ensureNumArgs(pos, "join", args, 2)
	sep, ok := args[1].(string)
	if !ok {
		panic(typeError(pos, "join() requires separator to be a string"))
	}
	if list, ok := args[0].(*[]Value); ok {
		strs := make([]string, len(*list))
		for i, v := range *list {
			s, ok := v.(string)
			if !ok {
				panic(typeError(pos, "join() requires all list elements to be strs"))
			}
			strs[i] = s
		}
		joined := strings.Join(strs, sep)
		return Value(joined)
	}
	panic(typeError(pos, "join() requires first argument to be a list"))
}

func lenFunc(interp *interpreter, pos Position, args []Value) Value {
	ensureNumArgs(pos, "len", args, 1)
	var length int
	switch arg := args[0].(type) {
		case string:
			length = len([]rune(arg))
		case *[]Value:
			length = len(*arg)
		case map[string]Value:
			length = len(arg)
		default:
			panic(typeError(pos, "len() requires a string, list, or map"))
	}
	return Value(length)
}

func lowerFunc(interp *interpreter, pos Position, args []Value) Value {
	ensureNumArgs(pos, "lower", args, 1)
	if s, ok := args[0].(string); ok {
		return Value(strings.ToLower(s))
	}
	panic(typeError(pos, "lower() requires a string"))
}

func printFunc(interp *interpreter, pos Position, args []Value) Value {
	strs := make([]interface{}, len(args))
	for i, a := range args {
		strs[i] = toString(a, false) 
	}
	fmt.Fprint(interp.stdout, strs...)
	return Value(nil)
}

var Colors = map[string]string{
	
	"Color_Off" : "\033[0m",       // Text Reset
	
	// Regular Colors
	"Black" : "\033[0;30m",        // Black
	"Red" : "\033[0;31m",          // Red
	"Green" : "\033[0;32m",        // Green
	"Yellow" : "\033[0;33m",       // Yellow
	"Blue" : "\033[0;34m",         // Blue
	"Purple" : "\033[0;35m",       // Purple
	"Cyan" : "\033[0;36m",         // Cyan
	"White" : "\033[0;37m",        // White
	
	// Bold
	"BBlack" : "\033[1;30m",       // Black
	"BRed" : "\033[1;31m",         // Red
	"BGreen" : "\033[1;32m",       // Green
	"BYellow" : "\033[1;33m",      // Yellow
	"BBlue" : "\033[1;34m",        // Blue
	"BPurple" : "\033[1;35m",      // Purple
	"BCyan" : "\033[1;36m",        // Cyan
	"BWhite" : "\033[1;37m",       // White
	
	// Underline
	"UBlack" : "\033[4;30m",       // Black
	"URed" : "\033[4;31m",         // Red
	"UGreen" : "\033[4;32m",       // Green
	"UYellow" : "\033[4;33m",      // Yellow
	"UBlue" : "\033[4;34m",        // Blue
	"UPurple" : "\033[4;35m",      // Purple
	"UCyan" : "\033[4;36m",        // Cyan
	"UWhite" : "\033[4;37m",       // White
	
	// Background
	"On_Black" : "\033[40m",       // Black
	"On_Red" : "\033[41m",         // Red
	"On_Green" : "\033[42m",       // Green
	"On_Yellow" : "\033[43m",      // Yellow
	"On_Blue" : "\033[44m",        // Blue
	"On_Purple" : "\033[45m",      // Purple
	"On_Cyan" : "\033[46m",        // Cyan
	"On_White" : "\033[47m",       // White
	
	// High Intensty
	"IBlack" : "\033[0;90m",       // Black
	"IRed" : "\033[0;91m",         // Red
	"IGreen" : "\033[0;92m",       // Green
	"IYellow" : "\033[0;93m",      // Yellow
	"IBlue" : "\033[0;94m",        // Blue
	"IPurple" : "\033[0;95m",      // Purple
	"ICyan" : "\033[0;96m",        // Cyan
	"IWhite" : "\033[0;97m",       // White
	
	// Bold High Intensty
	"BIBlack" : "\033[1;90m",      // Black
	"BIRed" : "\033[1;91m",        // Red
	"BIGreen" : "\033[1;92m",      // Green
	"BIYellow" : "\033[1;93m",     // Yellow
	"BIBlue" : "\033[1;94m",       // Blue
	"BIPurple" : "\033[1;95m",     // Purple
	"BICyan" : "\033[1;96m",       // Cyan
	"BIWhite" : "\033[1;97m",      // White
	
	// High Intensty backgrounds
	"On_IBlack" : "\033[0;100m",   // Black
	"On_IRed" : "\033[0;101m",     // Red
	"On_IGreen" : "\033[0;102m",   // Green
	"On_IYellow" : "\033[0;103m",  // Yellow
	"On_IBlue" : "\033[0;104m",    // Blue
	"On_IPurple" : "\033[10;95m",  // Purple
	"On_ICyan" : "\033[0;106m",    // Cyan
	"On_IWhite" : "\033[0;107m",   // White
}

func printClnFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) <= 0 {
		panic(typeError(pos, "readline() requires more than 0 args, got %d", len(args)))
	}
	col, _ := args[0].(string)
	if value, ok := Colors[col]; ok {
		strs := ""
		for i := 0; i < len(args) - 1; i++ {
			// strs += toString(args[i+1], false) + " "
			if i == len(args) - 2 { strs += toString(args[i+1], false) } else { strs += toString(args[i+1], false) + " " }
		}
		fmt.Fprintln(colorable.NewColorableStdout(), value + strs + "\033[0m")
	} else {
		strs := ""
		for i := 0; i < len(args); i++ {
			if i == len(args) - 1 { strs += toString(args[i], false) } else { strs += toString(args[i], false) + " " }
		}
		fmt.Fprintln(interp.stdout, strs)
	}
	return Value(nil)
}

func printCFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) <= 0 {
		panic(typeError(pos, "readline() requires more than 0 args, got %d", len(args)))
	}
	col, _ := args[0].(string)
	if value, ok := Colors[col]; ok {
		strs := ""
		for i := 0; i < len(args) - 1; i++ {
			// strs += toString(args[i+1], false) + " "
			if i == len(args) - 2 { strs += toString(args[i+1], false) } else { strs += toString(args[i+1], false) + " " }
		}
		fmt.Fprint(colorable.NewColorableStdout(), value + strs + "\033[0m")
	} else {
		strs := ""
		for i := 0; i < len(args); i++ {
			if i == len(args) - 1 { strs += toString(args[i], false) } else { strs += toString(args[i], false) + " " }
		}
		fmt.Fprint(interp.stdout, strs)
	}
	return Value(nil)
}

func printlnFunc(interp *interpreter, pos Position, args []Value) Value {
	strs := make([]interface{}, len(args))
	for i, a := range args {
		strs[i] = toString(a, false) 
	}
	fmt.Fprintln(interp.stdout, strs...)
	return Value(nil)
}

func readlineFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) > 0 {
		panic(typeError(pos, "readline() requires only no arg, got %d", len(args)))
	}
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	if err := scanner.Err(); err != nil {
		return Value(nil)
	}
	input := scanner.Text()
    return Value(input)
}

func rangeFunc(interp *interpreter, pos Position, args []Value) Value {
	ensureNumArgs(pos, "range", args, 1)
	if n, ok := args[0].(int); ok {
		if n < 0 {
			panic(valueError(pos, "range() argument must not be negative"))
		}
		nums := make([]Value, n)
		for i := 0; i < n; i++ {
			nums[i] = i
		}
		return Value(&nums)
	}
	panic(typeError(pos, "range() requires an int"))
}

func readDirFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) < 1 || len(args) > 2 {
		panic(typeError(pos, "fs.readDir() requires 1 or 2 args, got %d", len(args)))
	}
	
	readingMode := -1
	
	if len(args) == 2 {
		if args[1] == 0 {
			readingMode = 0
		} else if args[1] == 1 {
			readingMode = 1
		}
	}

	dirPath, ok := args[0].(string)
	if !ok {
		fmt.Println(typeError(pos, "fs.readDir() argument must be a string"))
	}
	dir, err := os.Open(getAbsPath(dirPath, interp.absDir))
	
	if err != nil {
		fmt.Println(typeError(pos, "fs.readDir() argument must be a string"))
	}
	
	defer dir.Close()

	fileInfos, _ := dir.Readdir(-1)

	var filenames []string
	for _, fileInfo := range fileInfos {
		if readingMode == 0 {
			if fileInfo.Mode().IsRegular() {
				filenames = append(filenames, fileInfo.Name())
			}
		} else if readingMode == 1 {
			if !fileInfo.Mode().IsRegular() {
				filenames = append(filenames, fileInfo.Name())
			}
		} else {
			filenames = append(filenames, fileInfo.Name())
		}
	}

	return stringsToList(filenames)
}

func getAbsPath(filePath, absDir string) string {
	absPath := filepath.Join(absDir, filePath)
	_, err := os.Stat(absPath)
	if err == nil {
		return absPath
	} else if os.IsNotExist(err) {
		return filePath
	} else {
		return filePath
	}
}

func appendFileFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) != 2 {
		panic(typeError(pos, "fs.appendFile() requires 2 arg, got %d", len(args)))
	}

	var filePath string
	var content string
	var ok bool
	filePath, ok = args[0].(string)
	if !ok {
		panic(typeError(pos, "fs.appendFile() arguments[0] must be a string"))
	}
	content, ok = args[1].(string)
	if !ok {
		panic(typeError(pos, "fs.appendFile() arguments[1] must be a string"))
	}
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return Value(false)
	}
	defer file.Close()

	_, err = file.WriteString(content)
	if err != nil {
		return Value(false)
	}
	
	return Value(true)
}


func writeFileFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) != 2 {
		panic(typeError(pos, "fs.writeFile() requires 2 arg, got %d", len(args)))
	}

	var filePath string
	var content string
	var ok bool
	filePath, ok = args[0].(string)
	if !ok {
		panic(typeError(pos, "fs.writeFile() arguments[0] must be a string"))
	}
	content, ok = args[1].(string)
	if !ok {
		panic(typeError(pos, "fs.writeFile() arguments[1] must be a string"))
	}
	// Write the UTF-8 encoded bytes to the file
	err := ioutil.WriteFile(filePath, []byte(content), 0644)
	if err != nil {
		return Value(false)
	}
	return Value(true)
}


func makeDirAllFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) != 1 {
		panic(typeError(pos, "fs.makeDirAll() requires only 1 arg, got %d", len(args)))
	}
	
	dirPath, ok := args[0].(string)
	if !ok {
		panic(typeError(pos, "fs.makeDirAll() arguments[0] must be a string"))
	}
	err := os.MkdirAll(dirPath, os.ModePerm)
	if err != nil {
		return Value(false)
	}
	return Value(true)
}

func readFileFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) != 1 {
		panic(typeError(pos, "fs.readFile() requires only 1 arg, got %d", len(args)))
	}
	var b []byte
	var err error
	filePath, ok := args[0].(string)
	if !ok {
		panic(typeError(pos, "fs.readFile() argument must be a string"))
	}
	b, err = ioutil.ReadFile(getAbsPath(filePath, interp.absDir))
	if err != nil {
		panic(runtimeError(pos, "fs.readFile() error: %v", err))
	}
	return Value(string(b))
}


func removeAllFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) != 1 {
		panic(typeError(pos, "fs.removeAll() requires only 1 arg, got %d", len(args)))
	}
	filePath, ok := args[0].(string)
	if !ok {
		panic(typeError(pos, "fs.removeAll() arguments[0] must be a string"))
	}
	err := os.RemoveAll(filePath)
	if err != nil {
		return Value(false)
	}
	return Value(true)
}

func removeFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) != 1 {
		panic(typeError(pos, "fs.remove() requires only 1 arg, got %d", len(args)))
	}
	filePath, ok := args[0].(string)
	if !ok {
		panic(typeError(pos, "fs.remove() arguments[0] must be a string"))
	}
	err := os.Remove(filePath)
	if err != nil {
		return Value(false)
	}
	return Value(true)
}

func existsFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) != 1 {
		panic(typeError(pos, "fs.exists() requires only 1 arg, got %d", len(args)))
	}
	
	var path = args[0].(string)
	
	if _, err := os.Stat(getAbsPath(path, interp.absDir)); os.IsNotExist(err) {
		return Value(false)
	} else {
		return Value(true)
	}
}

func isDirFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) != 1 {
		panic(typeError(pos, "fs.isDir() requires 1 arg, got %d", len(args)))
	}
	
	var path = args[0].(string)
	
	info, err := os.Stat(getAbsPath(path, interp.absDir))
	if err != nil {
		return Value(nil)
	}

	if info.IsDir() {
		return Value(true)
	} else {
		return Value(false)
	}

}

func runeFunc(interp *interpreter, pos Position, args []Value) Value {
	ensureNumArgs(pos, "rune", args, 1)
	if s, ok := args[0].(string); ok {
		runes := []rune(s)
		if len(runes) != 1 {
			panic(valueError(pos, "rune() requires a 1-character string"))
		}
		return Value(int(runes[0]))
	}
	panic(typeError(pos, "rune() requires a string"))
}

func sliceFunc(interp *interpreter, pos Position, args []Value) Value {
	ensureNumArgs(pos, "slice", args, 3)
	start, sok := args[1].(int)
	end, eok := args[2].(int)
	if !sok || !eok {
		panic(typeError(pos, "slice() requires start and end to be ints"))
	}
	switch s := args[0].(type) {
	case string:
		runes := []rune(s)
		if start < 0 || end > len(runes) || start > end {
			panic(valueError(pos, "slice() start or end out of bounds"))
		}
		return Value(string(runes[start:end]))
		// return Value(s[start:end])
	case *[]Value:
		if start < 0 || end > len(*s) || start > end {
			panic(valueError(pos, "slice() start or end out of bounds"))
		}
		result := make([]Value, end-start)
		copy(result, (*s)[start:end])
		return Value(&result)
	default:
		panic(typeError(pos, "slice() requires first argument to be a str or list"))
	}
}

func sortFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) != 1 && len(args) != 2 {
		panic(typeError(pos, "sort() requires 1 or 2 args, got %d", len(args)))
	}
	list, ok := args[0].(*[]Value)
	if !ok {
		panic(typeError(pos, "sort() requires first argument to be a list"))
	}
	if len(*list) <= 1 {
		return Value(nil)
	}
	if len(args) == 1 {
		sort.SliceStable(*list, func(i, j int) bool {
			return evalLess(pos, (*list)[i], (*list)[j]).(bool)
		})
	} else {
		keyFunc, ok := args[1].(functionType)
		if !ok {
			panic(typeError(pos, "sort() requires second argument to be a function"))
		}
		// Decorate, sort, undecorate (so we only call key function
		// once per element)
		type pair struct {
			value Value
			key   Value
		}
		pairs := make([]pair, len(*list))
		for i, v := range *list {
			key := interp.callFunction(pos, keyFunc, []Value{v})
			pairs[i] = pair{v, key}
		}
		sort.SliceStable(pairs, func(i, j int) bool {
			return evalLess(pos, pairs[i].key, pairs[j].key).(bool)
		})
		values := make([]Value, len(pairs))
		for i, p := range pairs {
			values[i] = p.value
		}
		*list = values
	}
	return Value(nil)
}

func splitFunc(interp *interpreter, pos Position, args []Value) Value {
	if len(args) != 1 && len(args) != 2 {
		panic(typeError(pos, "split() requires 1 or 2 args, got %d", len(args)))
	}
	str, ok := args[0].(string)
	if !ok {
		panic(typeError(pos, "split() requires first argument to be a string"))
	}
	var parts []string
	if len(args) == 1 || args[1] == nil {
		parts = strings.Fields(str)
	} else if sep, ok := args[1].(string); ok {
		parts = strings.Split(str, sep)
	} else {
		panic(typeError(pos, "split() requires separator to be a str or nil"))
	}
	// fmt.Printf("%+v\n", stringsToList(parts))
	return stringsToList(parts)
}

func toString(value Value, quoteStr bool) string {
	var s string
	switch v := value.(type) {
	case nil:
		s = "nil"
	case bool:
		if v {
			s = "true"
		} else {
			s = "false"
		}
	case int:
		s = fmt.Sprintf("%d", v)
	case float64:
		s = fmt.Sprintf("%f", v)
	case string:
		if quoteStr {
			s = fmt.Sprintf("%q", v)
		} else {
			s = v
		}
	case *[]Value:
		strs := make([]string, len(*v))
		for i, v := range *v {
			strs[i] = toString(v, true)
		}
		s = fmt.Sprintf("[%s]", strings.Join(strs, ", "))
	case map[string]Value:
		strs := make([]string, 0, len(v))
		for k, v := range v {
			item := fmt.Sprintf("%q: %s", k, toString(v, true))
			strs = append(strs, item)
		}
		sort.Strings(strs) // Ensure str(output) is consistent
		s = fmt.Sprintf("{\n%s\n}", strings.Join(strs, ",\n"))
	case functionType:
		s = v.name()
	default:
		// Interpreter should never give us this
		panic(fmt.Sprintf("str() got unexpected type %T", v))
	}
	return s
}

func stringFunc(interp *interpreter, pos Position, args []Value) Value {
	ensureNumArgs(pos, "string", args, 1)
	return Value(toString(args[0], false))
}

func typeName(v Value) string {
	var t string
	switch v.(type) {
	case nil:
		t = "nil"
	case bool:
		t = "bool"
	case int:
		t = "int"
	case float64:
		t = "float"
	case string:
		t = "string"
	case *[]Value:
		t = "list"
	case map[string]Value:
		t = "map"
	case functionType:
		t = "function"
	default:
		// Interpreter should never give us this
		panic(fmt.Sprintf("type() got unexpected type %T", v))
	}
	return t
}

func typeFunc(interp *interpreter, pos Position, args []Value) Value {
	ensureNumArgs(pos, "type", args, 1)
	return Value(typeName(args[0]))
}

func upperFunc(interp *interpreter, pos Position, args []Value) Value {
	ensureNumArgs(pos, "upper", args, 1)
	if s, ok := args[0].(string); ok {
		return Value(strings.ToUpper(s))
	}
	panic(typeError(pos, "upper() requires a string"))
}
