package handlers

import (
	"net"
	"net/http"

	"github.com/labstack/echo/v4"
)

// ClientInfo describes the visitor's network as seen by this server.
type ClientInfo struct {
	IP          string `json:"ip"`
	City        string `json:"city,omitempty"`
	Region      string `json:"region,omitempty"`
	CountryCode string `json:"country_code,omitempty"`
	ISP         string `json:"isp,omitempty"`
	// Local is true for private and loopback addresses (for example during
	// development), which have no public location data.
	Local bool `json:"local,omitempty"`
}

// ClientInfoHandler returns the visitor's IP. Location and ISP lookup via
// ip-api.com is currently disabled (see the commented block below).
func ClientInfoHandler(c echo.Context) error {
	ip := c.RealIP()
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return c.JSON(http.StatusOK, ClientInfo{})
	}
	if parsed.IsPrivate() || parsed.IsLoopback() || parsed.IsUnspecified() || parsed.IsLinkLocalUnicast() {
		return c.JSON(http.StatusOK, ClientInfo{IP: ip, Local: true})
	}

	return c.JSON(http.StatusOK, ClientInfo{IP: ip})
}

/*
// ip-api.com lookup (disabled). To re-enable, uncomment this block and change
// ClientInfoHandler to call cachedGeo / lookupGeo / storeGeo.
//
// Note: ip-api's free tier is for non-commercial use and allows 45 requests a
// minute per server.
//
// import (
//	"encoding/json"
//	"fmt"
//	"log"
//	"sync"
//	"time"
// )
//
// const (
// 	geoLookupURL   = "http://ip-api.com/json/%s?fields=status,city,regionName,countryCode,isp"
// 	geoCacheTTL    = 24 * time.Hour
// 	geoCacheMax    = 10_000
// 	geoLookupLimit = 3 * time.Second
// )
//
// var geoHTTP = &http.Client{Timeout: geoLookupLimit}
//
// var geoCache = struct {
// 	sync.Mutex
// 	entries map[string]geoEntry
// }{entries: make(map[string]geoEntry)}
//
// type geoEntry struct {
// 	info    ClientInfo
// 	expires time.Time
// }
//
// type geoResponse struct {
// 	Status      string `json:"status"`
// 	City        string `json:"city"`
// 	RegionName  string `json:"regionName"`
// 	CountryCode string `json:"countryCode"`
// 	ISP         string `json:"isp"`
// }
//
// func cachedGeo(ip string) (ClientInfo, bool) {
// 	geoCache.Lock()
// 	defer geoCache.Unlock()
// 	e, ok := geoCache.entries[ip]
// 	if !ok || time.Now().After(e.expires) {
// 		delete(geoCache.entries, ip)
// 		return ClientInfo{}, false
// 	}
// 	return e.info, true
// }
//
// func storeGeo(ip string, info ClientInfo) {
// 	geoCache.Lock()
// 	defer geoCache.Unlock()
// 	if len(geoCache.entries) >= geoCacheMax {
// 		geoCache.entries = make(map[string]geoEntry)
// 	}
// 	geoCache.entries[ip] = geoEntry{info: info, expires: time.Now().Add(geoCacheTTL)}
// }
//
// func lookupGeo(c echo.Context, ip string) (ClientInfo, bool) {
// 	req, err := http.NewRequestWithContext(c.Request().Context(), http.MethodGet, fmt.Sprintf(geoLookupURL, ip), nil)
// 	if err != nil {
// 		return ClientInfo{}, false
// 	}
// 	resp, err := geoHTTP.Do(req)
// 	if err != nil {
// 		log.Printf("client-info lookup failed: %v", err)
// 		return ClientInfo{}, false
// 	}
// 	defer resp.Body.Close()
// 	if resp.StatusCode != http.StatusOK {
// 		log.Printf("client-info lookup: provider returned %d", resp.StatusCode)
// 		return ClientInfo{}, false
// 	}
//
// 	var g geoResponse
// 	if err := json.NewDecoder(resp.Body).Decode(&g); err != nil || g.Status != "success" {
// 		return ClientInfo{}, false
// 	}
// 	return ClientInfo{
// 		City:        g.City,
// 		Region:      g.RegionName,
// 		CountryCode: g.CountryCode,
// 		ISP:         g.ISP,
// 	}, true
// }
*/
