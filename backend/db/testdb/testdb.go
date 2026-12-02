// Package testdb sobe o PostgreSQL usado pelos testes de integração.
package testdb

import (
	"context"
	"fmt"
	"os"
	"sync"
	"testing"
)

// Dependency provisiona um container para um pacote de teste e devolve como
// derrubá-lo.
type Dependency func(ctx context.Context) (stop func(context.Context) error, err error)

// Run sobe as dependências do pacote que chamou, roda os testes e remove os
// containers no fim.
func Run(m *testing.M, dependencies ...Dependency) {
	ctx := context.Background()

	stops, err := boot(ctx, dependencies)
	if err != nil {
		shutdown(ctx, stops)
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}

	code := m.Run()
	shutdown(ctx, stops)
	os.Exit(code)
}

// boot sobe todas as dependências ao mesmo tempo, para um container lento não
// atrasar os outros.
func boot(ctx context.Context, dependencies []Dependency) ([]func(context.Context) error, error) {
	var (
		mu    sync.Mutex
		wg    sync.WaitGroup
		stops []func(context.Context) error
		errs  []error
	)

	for _, dependency := range dependencies {
		wg.Add(1)
		go func(dependency Dependency) {
			defer wg.Done()
			stop, err := dependency(ctx)

			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errs = append(errs, err)
				return
			}
			stops = append(stops, stop)
		}(dependency)
	}
	wg.Wait()

	if len(errs) > 0 {
		return stops, errs[0]
	}
	return stops, nil
}

// shutdown derruba o que subiu, mesmo que alguma parada falhe.
func shutdown(ctx context.Context, stops []func(context.Context) error) {
	for _, stop := range stops {
		if err := stop(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "falha ao derrubar container: %v\n", err)
		}
	}
}
