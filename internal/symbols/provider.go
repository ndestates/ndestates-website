package symbols

import "reflect"

// Symbols holds project-specific symbol exports for the piko interpreter.
var Symbols = make(map[string]map[string]reflect.Value)
