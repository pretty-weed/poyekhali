package main

import (
	"context"

	"flag"

	krpcgo "github.com/atburke/krpc-go"

	//"github.com/atburke/krpc-go/krpc"
	"github.com/atburke/krpc-go/spacecenter"
	pContext "github.com/pretty-weed/poyekhali/context"
	"github.com/pretty-weed/poyekhali/ksp"
	logger "github.com/pretty-weed/poyekhali/log"
	pTypes "github.com/pretty-weed/poyekhali/types"
	"github.com/pretty-weed/poyekhali/ui"
)

func setFlag(flagPtr *bool, value bool) {
	*flagPtr = value
}

var counter = 0

func main() {
	counter += 1
	var client *krpcgo.KRPCClient
	showUI := false
	launch := false
	connect := false

	flag.BoolFunc("ui", "show UI", func(_ string) error { setFlag(&showUI, true); return nil })
	flag.BoolFunc("launch", "launchify me, capn", func(_ string) error { setFlag(&launch, true); return nil })
	flag.BoolFunc("connect", "connect to server", func(_ string) error { setFlag(&connect, true); return nil })
	flag.Parse()
	ctx := pContext.NewContext()

	root, err := ksp.FindKSPRoot()
	if err != nil {
		panic(err)
	}
	ctx = pContext.WithGameRoot(ctx, root)
	if launch == true || connect == true {
		// Connect to the kRPC server with all default parameters.
		client = krpcgo.DefaultKRPCClient()
		err := client.Connect(context.Background())
		if err != nil {
			panic(err)
		}
		defer client.Close()

		sc := spacecenter.New(client)
		scWrapper := pTypes.SpaceCenterWrapper{SpaceCenter: sc}
		ctx = pContext.WithSpaceCenter(ctx, scWrapper)

	}

	if launch == true {
		vessel, _ := ctx.SpaceCenter().ActiveVessel()
		control, _ := vessel.Control()

		control.SetSAS(true)
		control.SetRCS(false)
		control.SetThrottle(1.0)
		control.ActivateNextStage()
	}
	if showUI == true {

		defer func() {
			logger.Flush()
		}()
		ui.Ui(ctx)
	}

}
