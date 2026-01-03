package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

const (
	Group   = "mengma.group.com"
	Version = "v1"
)

var (
	GroupVersion = schema.GroupVersion{Group: Group, Version: Version}
)

func init() {
	metav1.AddToGroupVersion(nil, GroupVersion)
}
