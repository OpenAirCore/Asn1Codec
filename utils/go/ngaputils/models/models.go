// Package models defines the local NGAP conversion model types used by
// ngaputils. They mirror the subset previously provided by the private
// openapi/models package so this repository has no private module dependency.
package models

type PlmnId struct {
	Mcc string
	Mnc string
}

type Snssai struct {
	Sst int32
	Sd  string
}

type AllowedSnssai struct {
	AllowedSnssai *Snssai
}

type GNbId struct {
	BitLength int32
	GNBValue  string
}

type GlobalRanNodeId struct {
	PlmnId  *PlmnId
	GNbId   *GNbId
	NgeNbId string
	N3IwfId string
}

type Tai struct {
	PlmnId *PlmnId
	Tac    string
}

type RatType string

const (
	RatType_EUTRA RatType = "EUTRA"
	RatType_NR    RatType = "NR"
	RatType_WLAN  RatType = "WLAN"
)

type TraceDepth string

const (
	TraceDepth_MINIMUM                     TraceDepth = "MINIMUM"
	TraceDepth_MEDIUM                      TraceDepth = "MEDIUM"
	TraceDepth_MAXIMUM                     TraceDepth = "MAXIMUM"
	TraceDepth_MINIMUM_WO_VENDOR_EXTENSION TraceDepth = "MINIMUM_WO_VENDOR_EXTENSION"
	TraceDepth_MEDIUM_WO_VENDOR_EXTENSION  TraceDepth = "MEDIUM_WO_VENDOR_EXTENSION"
	TraceDepth_MAXIMUM_WO_VENDOR_EXTENSION TraceDepth = "MAXIMUM_WO_VENDOR_EXTENSION"
)

type TraceData struct {
	TraceRef                 string
	TraceDepth               TraceDepth
	InterfaceList            string
	CollectionEntityIpv4Addr string
	CollectionEntityIpv6Addr string
}
