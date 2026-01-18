// Package parser provides functionality for evaluating HCL expressions.
// This file contains expression evaluation logic for resolving variable references,
// arithmetic operations, and conditional expressions.
package parser

import (
	"fmt"

	"github.com/hashicorp/hcl/v2"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/function"
	"github.com/zclconf/go-cty/cty/function/stdlib"
)

// EvalContext holds the context for evaluating HCL expressions.
type EvalContext struct {
	// Variables contains resolved variable values.
	Variables map[string]cty.Value

	// Locals contains local variable values.
	Locals map[string]cty.Value

	// MaxDepth limits expression evaluation depth to prevent infinite loops.
	MaxDepth int

	// currentDepth tracks the current evaluation depth.
	currentDepth int
}

// NewEvalContext creates a new evaluation context with the given variables.
func NewEvalContext(variables map[string]interface{}) *EvalContext {
	ctx := &EvalContext{
		Variables:    make(map[string]cty.Value),
		Locals:       make(map[string]cty.Value),
		MaxDepth:     100, // Default max depth
		currentDepth: 0,
	}

	// Convert variables to cty.Values.
	for name, val := range variables {
		ctx.Variables[name] = convertToCtyValue(val)
	}

	return ctx
}

// convertToCtyValue converts a Go interface{} to a cty.Value.
func convertToCtyValue(val interface{}) cty.Value {
	switch v := val.(type) {
	case string:
		return cty.StringVal(v)
	case int:
		return cty.NumberIntVal(int64(v))
	case int64:
		return cty.NumberIntVal(v)
	case float64:
		return cty.NumberFloatVal(v)
	case bool:
		return cty.BoolVal(v)
	case cty.Value:
		return v
	default:
		// For unknown types, return null.
		return cty.NullVal(cty.DynamicPseudoType)
	}
}

// EvaluateExpression evaluates an HCL expression and returns its value.
// This function handles variable references, arithmetic, and simple operations.
func (ctx *EvalContext) EvaluateExpression(expr hcl.Expression) (cty.Value, error) {
	if ctx.currentDepth >= ctx.MaxDepth {
		return cty.NullVal(cty.DynamicPseudoType), fmt.Errorf("expression evaluation depth exceeded max depth %d", ctx.MaxDepth)
	}

	ctx.currentDepth++
	defer func() {
		ctx.currentDepth--
	}()

	// Create HCL eval context with variables and basic functions.
	// For MVP, we include a minimal set of commonly used functions.
	hclCtx := &hcl.EvalContext{
		Variables: map[string]cty.Value{
			"var":   cty.ObjectVal(ctx.Variables),
			"local": cty.ObjectVal(ctx.Locals),
		},
		Functions: map[string]function.Function{
			// Math functions
			"abs":   stdlib.AbsoluteFunc,
			"ceil":  stdlib.CeilFunc,
			"floor": stdlib.FloorFunc,
			"max":   stdlib.MaxFunc,
			"min":   stdlib.MinFunc,
			"pow":   stdlib.PowFunc,
			"int":   stdlib.IntFunc,
			// String functions
			"upper": stdlib.UpperFunc,
			"lower": stdlib.LowerFunc,
			"join":  stdlib.JoinFunc,
			"split": stdlib.SplitFunc,
			"trim":  stdlib.TrimFunc,
		},
	}

	val, diags := expr.Value(hclCtx)
	if diags != nil && diags.HasErrors() {
		return cty.NullVal(cty.DynamicPseudoType), fmt.Errorf("expression evaluation error: %v", diags)
	}

	return val, nil
}

// EvaluateConditional evaluates a conditional expression (ternary operator).
// Returns the boolean result of the condition.
func (ctx *EvalContext) EvaluateConditional(expr hcl.Expression) (bool, error) {
	val, err := ctx.EvaluateExpression(expr)
	if err != nil {
		return false, err
	}

	if val.Type() != cty.Bool {
		return false, fmt.Errorf("conditional expression must evaluate to bool, got %s", val.Type().FriendlyName())
	}

	return val.True(), nil
}

// EvaluateCount evaluates a count attribute expression.
// Returns the integer count value.
func (ctx *EvalContext) EvaluateCount(expr hcl.Expression) (int, error) {
	val, err := ctx.EvaluateExpression(expr)
	if err != nil {
		return 0, err
	}

	if !val.Type().Equals(cty.Number) {
		return 0, fmt.Errorf("count must be a number, got %s", val.Type().FriendlyName())
	}

	// Convert to int.
	bf := val.AsBigFloat()
	intVal, _ := bf.Int64()
	return int(intVal), nil
}

// EvaluateForEach evaluates a for_each attribute expression.
// Returns a map of keys to values.
func (ctx *EvalContext) EvaluateForEach(expr hcl.Expression) (map[string]cty.Value, error) {
	val, err := ctx.EvaluateExpression(expr)
	if err != nil {
		return nil, err
	}

	if !val.Type().IsMapType() && !val.Type().IsObjectType() && !val.Type().IsSetType() {
		return nil, fmt.Errorf("for_each must be a map, object, or set, got %s", val.Type().FriendlyName())
	}

	result := make(map[string]cty.Value)

	if val.Type().IsMapType() || val.Type().IsObjectType() {
		// Iterate over map/object.
		for it := val.ElementIterator(); it.Next(); {
			key, value := it.Element()
			keyStr := key.AsString()
			result[keyStr] = value
		}
	} else if val.Type().IsSetType() {
		// Iterate over set.
		for it := val.ElementIterator(); it.Next(); {
			key, value := it.Element()
			keyStr := key.AsString()
			result[keyStr] = value
		}
	}

	return result, nil
}

// SetLocal sets a local variable value.
func (ctx *EvalContext) SetLocal(name string, value cty.Value) {
	if ctx.Locals == nil {
		ctx.Locals = make(map[string]cty.Value)
	}
	ctx.Locals[name] = value
}

// GetVariable gets a variable value.
func (ctx *EvalContext) GetVariable(name string) (cty.Value, bool) {
	val, ok := ctx.Variables[name]
	return val, ok
}
