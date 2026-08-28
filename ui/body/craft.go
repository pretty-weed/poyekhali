package body

import (
	"fmt"

	pTypes "github.com/pretty-weed/poyekhali/types"
	pWidgets "github.com/pretty-weed/poyekhali/ui/widgets"
	"github.com/pretty-weed/poyekhali/util"
)

type CraftTab struct {
	*pWidgets.Controls
}

func NewCraftTab(ctx pTypes.ContextIface) *CraftTab {

	if ctx.Vehicle() == nil {
		util.FlushAndPanic(fmt.Errorf("Nil vehicle dood"))
	}

	controls := pWidgets.NewControls(ctx)

	//tw := tui.Widget(vThrottle)
	return &CraftTab{controls}

}
