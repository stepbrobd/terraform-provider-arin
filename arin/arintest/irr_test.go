package arintest

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stepbrobd/terraform-provider-arin/arin"
)

func TestIRRLifecycle(t *testing.T) {
	ctx := context.Background()
	srv := New(t, "KEY", "ORG")
	c, err := arin.New(srv.URL, "KEY", "ORG")
	if err != nil {
		t.Fatal(err)
	}

	created, err := c.RouteCreate(ctx, "192.0.2.0/24", 64496, arin.IRRRoute{
		Prefix:      "192.0.2.0/24",
		OriginAS:    "AS64496",
		Description: arin.MakeLines([]string{"test route"}),
	})
	if err != nil {
		t.Fatal(err)
	}
	// the fake mirrors ote's padded rendering
	if created.Prefix != "192.000.002.000/24" || created.Version != 4 {
		t.Fatalf("created = %+v", created)
	}
	if created.NetHandle == "" || created.Created == "" || created.OrgHandle != "ORG" {
		t.Fatalf("created = %+v", created)
	}
	// poc links are system generated from the org, not client supplied
	wantPocs := []arin.PocLinkRef{{Function: "AD", Handle: "POC-ARIN"}, {Function: "T", Handle: "POC-ARIN"}, {Function: "R", Handle: "POC-ARIN"}}
	if len(created.PocLinks) != len(wantPocs) {
		t.Fatalf("pocLinks = %+v", created.PocLinks)
	}
	for i, want := range wantPocs {
		if created.PocLinks[i] != want {
			t.Fatalf("pocLinks = %+v", created.PocLinks)
		}
	}

	// duplicate create fails
	if _, err := c.RouteCreate(ctx, "192.0.2.0/24", 64496, arin.IRRRoute{Prefix: "192.0.2.0/24", OriginAS: "AS64496"}); err == nil {
		t.Fatal("duplicate create accepted")
	}

	// client-supplied poc links are rejected like live arin
	_, err = c.RouteCreate(ctx, "203.0.113.0/24", 64497, arin.IRRRoute{
		Prefix:   "203.0.113.0/24",
		OriginAS: "AS64497",
		PocLinks: []arin.PocLinkRef{{Function: "AD", Handle: "EXA-ARIN"}},
	})
	if err == nil {
		t.Fatal("client-supplied pocLinks accepted")
	}
	if aerr, ok := errors.AsType[*arin.Error](err); ok {
		if aerr.Code != arin.CodeEntityValidation {
			t.Fatalf("err code = %q", aerr.Code)
		}
	} else if !strings.Contains(err.Error(), "system generated") {
		t.Fatalf("err = %v", err)
	}

	got, err := c.Route(ctx, "192.0.2.0/24", 64496)
	if err != nil {
		t.Fatal(err)
	}
	firstMod := got.Modified

	upd, err := c.RouteUpdate(ctx, "192.0.2.0/24", 64496, arin.IRRRoute{
		Prefix:      "192.0.2.0/24",
		OriginAS:    "AS64496",
		Description: arin.MakeLines([]string{"renamed"}),
	})
	if err != nil {
		t.Fatal(err)
	}
	if upd.Modified == firstMod {
		t.Fatal("lastModified did not change on update")
	}
	if got := upd.Description.Strings()[0]; got != "renamed" {
		t.Fatalf("description = %q", got)
	}

	list, err := c.Routes(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("routes = %+v err = %v", list, err)
	}

	if err := c.RouteDelete(ctx, "192.0.2.0/24", 64496); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Route(ctx, "192.0.2.0/24", 64496); !arin.IsMissing(err) {
		t.Fatalf("after delete err = %v", err)
	}

	// v6 route: the fake only pads v4, so the prefix round-trips verbatim
	createdV6, err := c.RouteCreate(ctx, "2001:db8::/32", 64496, arin.IRRRoute{
		Prefix:      "2001:db8::/32",
		OriginAS:    "AS64496",
		Description: arin.MakeLines([]string{"test v6 route"}),
	})
	if err != nil {
		t.Fatal(err)
	}
	if createdV6.Version != 6 || createdV6.Prefix != "2001:db8::/32" {
		t.Fatalf("created v6 = %+v", createdV6)
	}
	if err := c.RouteDelete(ctx, "2001:db8::/32", 64496); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Route(ctx, "2001:db8::/32", 64496); !arin.IsMissing(err) {
		t.Fatalf("after v6 delete err = %v", err)
	}

	// aut-num and sets
	if _, err := c.AutNumCreate(ctx, 64496, arin.IRRAutNum{ASNumber: "AS64496", ASName: "EXAMPLE"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ASSetCreate(ctx, arin.IRRASSet{Name: "AS64496:AS-EXAMPLE", Members: []arin.NameRef{{Name: "AS64496"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.RouteSetCreate(ctx, arin.IRRRouteSet{Name: "RS-EXAMPLE", MPMembers: []arin.NameRef{{Name: "2001:db8::/32"}}}); err != nil {
		t.Fatal(err)
	}
	sets, err := c.ASSets(ctx)
	if err != nil || len(sets) != 1 || sets[0].Name != "AS64496:AS-EXAMPLE" {
		t.Fatalf("assets = %+v err = %v", sets, err)
	}
	if _, err := c.RouteSet(ctx, "RS-EXAMPLE"); err != nil {
		t.Fatal(err)
	}
	if err := c.ASSetDelete(ctx, "AS64496:AS-EXAMPLE"); err != nil {
		t.Fatal(err)
	}
	if err := c.AutNumDelete(ctx, 64496); err != nil {
		t.Fatal(err)
	}
	if err := c.RouteSetDelete(ctx, "RS-EXAMPLE"); err != nil {
		t.Fatal(err)
	}
}

func TestIRRInjectAutoLinked(t *testing.T) {
	srv := New(t, "KEY", "ORG")
	c, err := arin.New(srv.URL, "KEY", "ORG")
	if err != nil {
		t.Fatal(err)
	}
	srv.InjectRoute(arin.IRRRoute{
		Prefix:              "192.0.2.0/24",
		OriginAS:            "AS64496",
		AutoLinkedRoaHandle: "abc123",
	})
	got, err := c.Route(context.Background(), "192.0.2.0/24", 64496)
	if err != nil {
		t.Fatal(err)
	}
	if got.AutoLinkedRoaHandle != "abc123" {
		t.Fatalf("got = %+v", got)
	}
}
