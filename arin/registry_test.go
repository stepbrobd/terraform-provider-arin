package arin

import (
	"bytes"
	"encoding/xml"
	"io"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// live ote captures from 2026-08-12, embedded verbatim

const netFixture = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><net xmlns="http://www.arin.net/regrws/core/v1" xmlns:ns2="http://www.arin.net/regrws/messages/v1"><pocLinks/><comment><line number="0">https://stepbrobd.com</line><line number="1">Geofeed https://stepbrobd.com/geofeed.csv</line></comment><netBlocks><netBlock><cidrLength>24</cidrLength><description>Direct Allocation</description><endAddress>023.161.104.255</endAddress><startAddress>023.161.104.000</startAddress><type>DA</type></netBlock></netBlocks><handle>NET-23-161-104-0-1</handle><netName>STEPBROBD</netName><orgHandle>STEPB</orgHandle><originASes/><parentNetHandle>NET-23-0-0-0-0</parentNetHandle><registrationDate>2023-08-31T17:50:06-04:00</registrationDate><version>4</version></net>`

const delegationFixture = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><delegation xmlns="http://www.arin.net/regrws/core/v1" xmlns:ns2="http://www.arin.net/regrws/ttl/v1"><delegationKeys><delegationKey><algorithm name="ECDSA Curve P-256 with SHA-256">13</algorithm><digest>2935C3B989F1B43F47CCBE08DC45D0F827D359E15E8CD1EA1EC2D8398022A1D8</digest><digestType name="SHA-256">2</digestType><keyTag>2371</keyTag><ns2:ttl>3600</ns2:ttl></delegationKey></delegationKeys><name>104.161.23.in-addr.arpa.</name><nameservers><nameserver>NS.YSUN.CO</nameserver><nameserver>NS.YSUN.FR</nameserver><nameserver>NS.YSUN.JP</nameserver><nameserver>NS.YSUN.US</nameserver></nameservers></delegation>`

// simple reassignment shape contributed with pr 8 for issue 7, it carries
// customerHandle in place of orgHandle

const netFixtureSimpleReassignment = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><net xmlns="http://www.arin.net/regrws/core/v1" xmlns:ns2="http://www.arin.net/regrws/messages/v1"><pocLinks/><customerHandle>C11787786</customerHandle><netBlocks><netBlock><cidrLength>40</cidrLength><description>Reassigned</description><endAddress>2604:8080:30FF:FFFF:FFFF:FFFF:FFFF:FFFF</endAddress><startAddress>2604:8080:3000:0000:0000:0000:0000:0000</startAddress><type>S</type></netBlock></netBlocks><handle>NET6-2604-8080-3000-1</handle><netName>SUPABASE-EXPERIMENTAL-AWS-01</netName><originASes/><parentNetHandle>NET6-2604-8080-1</parentNetHandle><registrationDate>2026-12-07T09:24:02-05:00</registrationDate><version>6</version></net>`

func TestNetDecodesLiveShape(t *testing.T) {
	var n Net
	if err := xml.Unmarshal([]byte(netFixture), &n); err != nil {
		t.Fatal(err)
	}
	if n.Handle != "NET-23-161-104-0-1" || n.NetName != "STEPBROBD" || n.OrgHandle != "STEPB" || n.CustomerHandle != "" {
		t.Fatalf("net = %+v", n)
	}
	if n.ParentNetHandle != "NET-23-0-0-0-0" || n.Version != 4 {
		t.Fatalf("net = %+v", n)
	}
	if got := n.Comment.Strings(); len(got) != 2 || got[1] != "Geofeed https://stepbrobd.com/geofeed.csv" {
		t.Fatalf("comment = %v", got)
	}
	if n.NetBlocks == nil || len(n.NetBlocks.Blocks) != 1 {
		t.Fatalf("netBlocks = %+v", n.NetBlocks)
	}
	b := n.NetBlocks.Blocks[0]
	if b.StartAddress != "023.161.104.000" || b.CIDRLength != 24 || b.Type != "DA" {
		t.Fatalf("netBlock = %+v", b)
	}
	// empty containers stay present as containers
	if n.PocLinks == nil || n.OriginASes == nil {
		t.Fatalf("containers lost: pocLinks=%v originASes=%v", n.PocLinks, n.OriginASes)
	}
}

func TestNetDecodesLiveShapeReassignment(t *testing.T) {
	var n Net
	if err := xml.Unmarshal([]byte(netFixtureSimpleReassignment), &n); err != nil {
		t.Fatal(err)
	}
	if n.Handle != "NET6-2604-8080-3000-1" || n.NetName != "SUPABASE-EXPERIMENTAL-AWS-01" {
		t.Fatalf("net = %+v", n)
	}
	if n.OrgHandle != "" || n.CustomerHandle != "C11787786" {
		t.Fatalf("net = %+v", n)
	}
	if n.ParentNetHandle != "NET6-2604-8080-1" || n.Version != 6 {
		t.Fatalf("net = %+v", n)
	}
	if n.NetBlocks == nil || len(n.NetBlocks.Blocks) != 1 {
		t.Fatalf("netBlocks = %+v", n.NetBlocks)
	}
	b := n.NetBlocks.Blocks[0]
	if b.StartAddress != "2604:8080:3000:0000:0000:0000:0000:0000" || b.CIDRLength != 40 || b.Type != "S" {
		t.Fatalf("netBlock = %+v", b)
	}
	// empty containers stay present as containers
	if n.PocLinks == nil || n.OriginASes == nil {
		t.Fatalf("containers lost: pocLinks=%v originASes=%v", n.PocLinks, n.OriginASes)
	}
}

func TestNetRoundTrips(t *testing.T) {
	tests := map[string]string{
		"direct":              netFixture,
		"simple-reassignment": netFixtureSimpleReassignment,
	}

	for name, fixture := range tests {
		t.Run(name, func(t *testing.T) {
			var n Net
			if err := xml.Unmarshal([]byte(fixture), &n); err != nil {
				t.Fatal(err)
			}
			out, err := xml.Marshal(&n)
			if err != nil {
				t.Fatal(err)
			}
			var back Net
			if err := xml.Unmarshal(out, &back); err != nil {
				t.Fatal(err)
			}
			back.XMLName = n.XMLName
			if !reflect.DeepEqual(n, back) {
				t.Fatalf("round trip mismatch\nfirst: %+v\nback:  %+v", n, back)
			}
		})
	}
}

func TestDelegationDecodesLiveShape(t *testing.T) {
	var d Delegation
	if err := xml.Unmarshal([]byte(delegationFixture), &d); err != nil {
		t.Fatal(err)
	}
	if d.Name != "104.161.23.in-addr.arpa." {
		t.Fatalf("name = %q", d.Name)
	}
	if len(d.Nameservers) != 4 || d.Nameservers[0] != "NS.YSUN.CO" {
		t.Fatalf("nameservers = %v", d.Nameservers)
	}
	if d.Keys == nil || len(d.Keys.Keys) != 1 {
		t.Fatalf("keys = %+v", d.Keys)
	}
	k := d.Keys.Keys[0]
	if k.Algorithm.Value != "13" || k.DigestType.Value != "2" || k.KeyTag != 2371 || k.TTL != 3600 {
		t.Fatalf("key = %+v", k)
	}
	if k.Digest != "2935C3B989F1B43F47CCBE08DC45D0F827D359E15E8CD1EA1EC2D8398022A1D8" {
		t.Fatalf("digest = %q", k.Digest)
	}
}

func TestDelegationRoundTrips(t *testing.T) {
	var d Delegation
	if err := xml.Unmarshal([]byte(delegationFixture), &d); err != nil {
		t.Fatal(err)
	}
	out, err := xml.Marshal(&d)
	if err != nil {
		t.Fatal(err)
	}
	// the ttl element must keep its namespace on the wire
	if !strings.Contains(string(out), "http://www.arin.net/regrws/ttl/v1") {
		t.Fatalf("marshal lost the ttl namespace: %s", out)
	}
	var back Delegation
	if err := xml.Unmarshal(out, &back); err != nil {
		t.Fatal(err)
	}
	back.XMLName = d.XMLName
	if !reflect.DeepEqual(d, back) {
		t.Fatalf("round trip mismatch\nfirst: %+v\nback:  %+v", d, back)
	}
}

const coreNS = "http://www.arin.net/regrws/core/v1"

// elements lists every element and attribute of doc as a path with its
// trimmed text, sorted, namespaces resolved and core elided
func elements(t *testing.T, doc []byte) []string {
	t.Helper()
	d := xml.NewDecoder(bytes.NewReader(doc))
	var path []string
	var text strings.Builder
	var out []string
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		switch v := tok.(type) {
		case xml.StartElement:
			name := v.Name.Local
			if v.Name.Space != coreNS {
				name = v.Name.Space + " " + name
			}
			path = append(path, name)
			text.Reset()
			for _, a := range v.Attr {
				if a.Name.Space == "xmlns" || a.Name.Local == "xmlns" {
					continue
				}
				out = append(out, strings.Join(path, "/")+"@"+a.Name.Local+"="+a.Value)
			}
		case xml.CharData:
			text.Write(v)
		case xml.EndElement:
			out = append(out, strings.Join(path, "/")+"="+strings.TrimSpace(text.String()))
			text.Reset()
			path = path[:len(path)-1]
		}
	}
	slices.Sort(out)
	return out
}

// sortedDiff returns the entries of want missing from got and the entries
// of got missing from want, counting duplicates
func sortedDiff(want, got []string) (missing, extra []string) {
	i, j := 0, 0
	for i < len(want) && j < len(got) {
		switch {
		case want[i] == got[j]:
			i++
			j++
		case want[i] < got[j]:
			missing = append(missing, want[i])
			i++
		default:
			extra = append(extra, got[j])
			j++
		}
	}
	return append(missing, want[i:]...), append(extra, got[j:]...)
}

// updates send back the decoded object, so every element and attribute of
// a captured get has to survive decode and encode, the round trip tests go
// through the types both ways and cannot see a field the types drop
func TestRegistryEchoKeepsEveryElement(t *testing.T) {
	for name, tc := range map[string]struct {
		fixture string
		v       any
	}{
		"net direct":              {netFixture, &Net{}},
		"net simple reassignment": {netFixtureSimpleReassignment, &Net{}},
		"delegation":              {delegationFixture, &Delegation{}},
	} {
		t.Run(name, func(t *testing.T) {
			if err := xml.Unmarshal([]byte(tc.fixture), tc.v); err != nil {
				t.Fatal(err)
			}
			out, err := xml.Marshal(tc.v)
			if err != nil {
				t.Fatal(err)
			}
			missing, extra := sortedDiff(elements(t, []byte(tc.fixture)), elements(t, out))
			if len(missing) > 0 || len(extra) > 0 {
				t.Fatalf("echo drops %q and adds %q", missing, extra)
			}
		})
	}
}
