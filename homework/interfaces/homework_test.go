package main

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

// go test -v homework_test.go

var ErrUnknownDependency = errors.New("unknown dependency")

type UserService struct {
	// not need to implement
	NotEmptyStruct bool
}
type MessageService struct {
	// not need to implement
	NotEmptyStruct bool
}

type Container struct {
	deps map[string]any
}

func NewContainer() *Container {
	return &Container{
		deps: make(map[string]any),
	}
}

func (c *Container) RegisterType(name string, constructor any) {
	c.deps[name] = constructor
}

func (c *Container) RegisterSingletonType(name string, constructor any) {
	if cons, ok := constructor.(func() any); ok {
		c.deps[name] = cons()
	} else {
		c.deps[name] = constructor
	}
}

func (c *Container) Resolve(name string) (any, error) {
	dep, ok := c.deps[name]
	if !ok {
		return nil, ErrUnknownDependency
	}

	if cons, ok := dep.(func() any); ok {
		return cons(), nil
	}

	return dep, nil
}

func TestDIContainer(t *testing.T) {
	container := NewContainer()
	container.RegisterType("UserService", func() any {
		return &UserService{}
	})
	container.RegisterType("MessageService", func() any {
		return &MessageService{}
	})
	container.RegisterSingletonType("SingletonUserService", func() any {
		return &UserService{}
	})

	userService1, err := container.Resolve("UserService")
	assert.NoError(t, err)
	userService2, err := container.Resolve("UserService")
	assert.NoError(t, err)

	u1 := userService1.(*UserService)
	u2 := userService2.(*UserService)
	assert.False(t, u1 == u2)

	messageService, err := container.Resolve("MessageService")
	assert.NoError(t, err)
	assert.NotNil(t, messageService)

	paymentService, err := container.Resolve("PaymentService")
	assert.Error(t, err)
	assert.Nil(t, paymentService)

	singletonUserService1, err := container.Resolve("SingletonUserService")
	assert.NoError(t, err)
	singletonUserService2, err := container.Resolve("SingletonUserService")
	assert.NoError(t, err)

	u3 := singletonUserService1.(*UserService)
	u4 := singletonUserService2.(*UserService)
	assert.True(t, u3 == u4)
}
