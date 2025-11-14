// A generated module for FunctionCachingTest functions
//
// This module has been generated via dagger init and serves as a reference to
// basic module structure as you get started with Dagger.
//
// Two functions have been pre-created. You can modify, delete, or add to them,
// as needed. They demonstrate usage of arguments and return types using simple
// echo and grep commands. The functions can be called from the dagger CLI or
// from one of the SDKs.
//
// The first line in this comment block is a short description line and the
// rest is a long description with more detail on the module's purpose or usage,
// if appropriate. All modules should have a short description.

package main

import (
	"context"
	"dagger/function-caching-test/internal/dagger"
	"fmt"
	"time"
)

type FunctionCachingTest struct{}

func (m *FunctionCachingTest) DoSomething() error {
	fmt.Println("hello", time.Now().String())
	return nil
}

// +cache="never"
func (m *FunctionCachingTest) DoSomethingNoCache() error {
	fmt.Println("hello", time.Now().String())
	return nil
}

func (m *FunctionCachingTest) ReturnTime() string {
	return time.Now().String()
}

// +cache="session"
func (m *FunctionCachingTest) ReturnTimeSession() string {
	return time.Now().String()
}

// +cache="5s"
func (m *FunctionCachingTest) ReturnTime5s() string {
	return time.Now().String()
}

func (m *FunctionCachingTest) ChrisSecret() *dagger.Secret {
	return dag.SetSecret("mysecret", "hi chris")
}

func (m *FunctionCachingTest) BrettSecret() *dagger.Secret {
	return dag.SetSecret("mysecret", "hi brett")
}

// +cache="never"
func (m *FunctionCachingTest) ChrisSecretNoCache() *dagger.Secret {
	return dag.SetSecret("mysecret", "hi chris")
}

// +cache="never"
func (m *FunctionCachingTest) BrettSecretNoCache() *dagger.Secret {
	return dag.SetSecret("mysecret", "hi brett")
}

func (m *FunctionCachingTest) DriveRollsRoyce(ctx context.Context) error {
	return dag.Drive(dag.RollsRoyce().AsDriveCar()).DriveIt(ctx)
}
