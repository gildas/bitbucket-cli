package group

import "github.com/gildas/bitbucket-cli/cmd/common"

type Group struct {
	Name  string       `json:"name"  mapstructure:"name"`
	Slug  string       `json:"slug"  mapstructure:"slug"`
	Links common.Links `json:"links" mapstructure:"links"`
}

func (group Group) String() string {
	if group.Name == "" {
		return group.Slug
	}
	return group.Name
}
