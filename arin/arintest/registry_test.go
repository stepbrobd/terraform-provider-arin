package arintest

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/stepbrobd/terraform-provider-arin/arin"
)

// the net payload docs list the fields a net modify may neither alter nor
// omit, an echo with only net name or comment changed is accepted
func TestNetModifyLockedFields(t *testing.T) {
	ctx := context.Background()
	srv := New(t, "KEY", "ORG")
	blocks := func() *arin.NetBlocks {
		return &arin.NetBlocks{Blocks: []arin.NetBlock{{
			CIDRLength:   24,
			StartAddress: "192.000.002.000",
			EndAddress:   "192.000.002.255",
			Type:         "DA",
		}}}
	}
	srv.InjectNet(arin.Net{
		Handle:           "NET-ORG",
		NetName:          "ORGNET",
		OrgHandle:        "ORG",
		ParentNetHandle:  "NET-PARENT",
		RegistrationDate: "2023-01-01T00:00:00-04:00",
		Version:          4,
		NetBlocks:        blocks(),
	})
	srv.InjectNet(arin.Net{
		Handle:           "NET-CUST",
		NetName:          "CUSTNET",
		CustomerHandle:   "C00000001",
		ParentNetHandle:  "NET-ORG",
		RegistrationDate: "2026-12-07T09:24:02-05:00",
		Version:          4,
		NetBlocks:        blocks(),
	})
	c, err := arin.New(srv.URL, "KEY", "ORG")
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name   string
		handle string
		edit   func(*arin.Net)
		// the element named in the rejection, empty when accepted
		field string
	}{
		{"echo", "NET-ORG", func(*arin.Net) {}, ""},
		{"rename and comment", "NET-ORG", func(n *arin.Net) {
			n.NetName = "RENAMED"
			n.Comment = arin.MakeLines([]string{"hello"})
		}, ""},
		{"customer net echo", "NET-CUST", func(*arin.Net) {}, ""},
		{"handle omitted", "NET-ORG", func(n *arin.Net) { n.Handle = "" }, "handle"},
		{"registration date omitted", "NET-ORG", func(n *arin.Net) { n.RegistrationDate = "" }, "registrationDate"},
		{"net blocks omitted", "NET-ORG", func(n *arin.Net) { n.NetBlocks = nil }, "netBlocks"},
		{"net blocks altered", "NET-ORG", func(n *arin.Net) { n.NetBlocks.Blocks[0].CIDRLength = 25 }, "netBlocks"},
		{"org handle altered", "NET-ORG", func(n *arin.Net) { n.OrgHandle = "OTHER" }, "orgHandle"},
		{"org handle omitted", "NET-ORG", func(n *arin.Net) { n.OrgHandle = "" }, "orgHandle"},
		{"customer handle omitted", "NET-CUST", func(n *arin.Net) { n.CustomerHandle = "" }, "customerHandle"},
		{"parent omitted", "NET-ORG", func(n *arin.Net) { n.ParentNetHandle = "" }, "parentNetHandle"},
		{"version altered", "NET-ORG", func(n *arin.Net) { n.Version = 6 }, "version"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cur, err := c.Net(ctx, tc.handle)
			if err != nil {
				t.Fatal(err)
			}
			tc.edit(cur)
			_, err = c.NetUpdate(ctx, tc.handle, *cur)
			if tc.field == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			aerr, ok := errors.AsType[*arin.Error](err)
			if !ok || aerr.Status != http.StatusBadRequest || !strings.HasPrefix(aerr.Message, tc.field+": ") {
				t.Fatalf("err = %v, want a 400 naming %s", err, tc.field)
			}
		})
	}
}
