package tools

import (
	"context"
	"fmt"

	"github.com/zeiss/prompts"
)

// FunctionCaller is an interface for running tools.
type FunctionCaller interface {
	// Call runs the tools with the given function calls and returns the results as input messages.
	Call(ctx context.Context, calls ...prompts.OutputFunctionCall) ([]prompts.MessageContent, error)
}

var _ FunctionCaller = (*FunctionCallerImpl)(nil)

// FunctionCallerImpl is an implementation of the FunctionCaller interface.
type FunctionCallerImpl struct {
	registry Registry
}

// NewFunctionCallerImpl creates a new FunctionCallerImpl with the given registry.
func NewFunctionCallerImpl(registry Registry) *FunctionCallerImpl {
	return &FunctionCallerImpl{registry: registry}
}

// Call runs the tools with the given function calls and returns the results as input messages.
func (f *FunctionCallerImpl) Call(ctx context.Context, calls ...prompts.OutputFunctionCall) ([]prompts.MessageContent, error) {
	// g, gctx := errgroup.WithContext(ctx)

	// var results []prompts.MessageContent
	// for _, call := range calls {
	// 	if callback, ok := f.registry.Get(call.Name); ok {
	// 		g.Go(func() error {
	// 			result, err := callback(gctx, call.Arguments)
	// 			if utilx.NotNil(err) {
	// 				return err
	// 			}

	// 			results = append(results, result.(prompts.MessageContent))
	// 			return nil
	// 		})
	// 	}
	// }

	// if err := g.Wait(); err != nil {
	// 	return nil, err
	// }

	// return results, nil
	//
	return nil, fmt.Errorf("unimplemented")
}
