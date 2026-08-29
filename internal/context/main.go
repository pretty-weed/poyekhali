package poyekhali_context

//go:generate go run ctx_gen.go
import (
	"context"
	"fmt"
	"time"

	krpcgo "github.com/atburke/krpc-go"
	pTypes "github.com/pretty-weed/poyekhali/types"
)

type ContextKey string

type Context struct {
	ctx context.Context
}

// Wrapper methods to satisfy context.Context
func (c Context) Deadline() (time.Time, bool) {
	return c.ctx.Deadline()
}

func (c Context) Done() <-chan struct{} {
	return c.ctx.Done()
}

func (c Context) Err() error {
	return c.ctx.Err()
}

func (c Context) Value(key any) any {
	return c.ctx.Value(key)
}

func (c Context) String() string {

	var client pTypes.ClientInterface
	var sc pTypes.SpaceCenterInterface
	sc = c.SpaceCenter()
	if sc != nil {
		client = sc.Client()

	} else {
		client = nil
	}
	save := c.Save()

	install := c.Install()
	root := c.GameRoot()
	return fmt.Sprintf(
		"Context: Spacecenter: %v, Spacecenter.Client; %v, Save: %s, Install: %s, GameRoot: %s",
		sc,
		client,
		save,
		install,
		root,
	)
}

func (c Context) GetClient() pTypes.ClientInterface {
	sc := c.SpaceCenter()
	var client *krpcgo.KRPCClient = nil
	if sc != nil {
		wrapper := sc.(pTypes.SpaceCenterWrapper)
		client = wrapper.Client().(*krpcgo.KRPCClient)
	}
	return pTypes.ClientInterface(client)
}

func NewContext() Context {
	return Context{context.Background()}
}

func WithValue(parent context.Context, key ContextKey, value any) Context {
	return Context{context.WithValue(parent, key, value)}
}
