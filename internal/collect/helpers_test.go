package collect

import (
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
)

type runtimeObject = runtime.Object

func typesUID(s string) types.UID { return types.UID(s) }
