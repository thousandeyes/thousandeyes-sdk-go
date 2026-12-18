# BGPUpdatesAPI

All URIs are relative to *https://api.thousandeyes.com/v7*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetBgpUpdates**](BGPUpdatesAPI.md#GetBgpUpdates) | **Get** /bgp/updates | List BGP updates



## GetBgpUpdates

> BgpUpdates GetBgpUpdates().Aid(aid).Max(max).Cursor(cursor).Expand(expand).StartDate(startDate).EndDate(endDate).Prefixes(prefixes).OriginAses(originAses).AsPaths(asPaths).RpkiStatuses(rpkiStatuses).UpdateType(updateType).MonitorIds(monitorIds).Communities(communities).Execute()

List BGP updates

Retrieves a paginated list of BGP updates for prefixes tracked by the account group.
When the `prefixes` filter is omitted, updates are returned for all prefixes currently tracked by the account group.
Use the returned pagination links to request subsequent pages.

**Required permissions**

For access requirements that apply to all API operations, see [API access and permissions](https://developer.cisco.com/docs/thousandeyes/v7/authentication/#api-access-and-permissions).

This operation doesn't require any additional permissions.


### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
    "time"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/bgpupdates"
)

func main() {
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)
	max := int32(20) // int32 | Maximum number of BGP updates to return. (optional) (default to 20)
	cursor := "cursor_example" // string | (Optional) Opaque cursor used for pagination. Clients should use `next` value from `_links` instead of this parameter. (optional)
	expand := []bgpupdates.BgpDataExpandOption{bgpupdates.BgpDataExpandOption("monitor")} // []BgpDataExpandOption | Optional expansions. Pass `expand=monitor` to replace monitor IDs with full BGP monitor objects. (optional)
	startDate := time.Now() // time.Time | Use with the `endDate` parameter. Include the complete time (hours, minutes, and seconds) in UTC time zone, following the ISO 8601 date-time format. See the example for reference. Please note that this parameter can't be used with `window`. (optional)
	endDate := time.Now() // time.Time | Defaults to current time the request is made. Use with the `startDate` parameter. Include the complete time (hours, minutes, and seconds) in UTC time zone, following the ISO 8601 date-time format. See the example for reference. Please note that this parameter can't be used with `window`. (optional)
	prefixes := []string{"192.0.2.0/24"} // []string | Prefix CIDR filters. Repeat the parameter to filter by multiple prefixes. (optional)
	originAses := []int64{int64(123)} // []int64 | Origin AS filters. Repeat the parameter to filter by multiple ASNs. (optional)
	asPaths := []string{"64512 64513"} // []string | AS path filters, expressed as a space-separated list of ASNs. Repeat the parameter to filter by multiple AS paths. (optional)
	rpkiStatuses := []bgpupdates.BgpRpkiStatus{bgpupdates.BgpRpkiStatus("Valid")} // []BgpRpkiStatus | RPKI status filters. (optional)
	updateType := []bgpupdates.BgpUpdateType{bgpupdates.BgpUpdateType("announcement")} // []BgpUpdateType | BGP update type filters. (optional)
	monitorIds := []string{"101"} // []string | BGP monitor ID filters. Repeat the parameter to filter by multiple monitors. Get `monitorId` from the `/monitors` endpoint. (optional)
	communities := []string{"64512:100"} // []string | BGP community filters. Repeat the parameter to filter by multiple communities. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*bgpupdates.BGPUpdatesAPIService)(&apiClient.Common)

	resp, r, err := api.GetBgpUpdates().Aid(aid).Max(max).Cursor(cursor).Expand(expand).StartDate(startDate).EndDate(endDate).Prefixes(prefixes).OriginAses(originAses).AsPaths(asPaths).RpkiStatuses(rpkiStatuses).UpdateType(updateType).MonitorIds(monitorIds).Communities(communities).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BGPUpdatesAPI.GetBgpUpdates`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `GetBgpUpdates`: BgpUpdates
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `BGPUpdatesAPI.GetBgpUpdates`: %v\n", string(respJSON))
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a ApiGetBgpUpdatesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 
 **max** | **int32** | Maximum number of BGP updates to return. | [default to 20]
 **cursor** | **string** | (Optional) Opaque cursor used for pagination. Clients should use &#x60;next&#x60; value from &#x60;_links&#x60; instead of this parameter. | 
 **expand** | [**[]BgpDataExpandOption**](BgpDataExpandOption.md) | Optional expansions. Pass &#x60;expand&#x3D;monitor&#x60; to replace monitor IDs with full BGP monitor objects. | 
 **startDate** | **time.Time** | Use with the &#x60;endDate&#x60; parameter. Include the complete time (hours, minutes, and seconds) in UTC time zone, following the ISO 8601 date-time format. See the example for reference. Please note that this parameter can&#39;t be used with &#x60;window&#x60;. | 
 **endDate** | **time.Time** | Defaults to current time the request is made. Use with the &#x60;startDate&#x60; parameter. Include the complete time (hours, minutes, and seconds) in UTC time zone, following the ISO 8601 date-time format. See the example for reference. Please note that this parameter can&#39;t be used with &#x60;window&#x60;. | 
 **prefixes** | **[]string** | Prefix CIDR filters. Repeat the parameter to filter by multiple prefixes. | 
 **originAses** | **[]int64** | Origin AS filters. Repeat the parameter to filter by multiple ASNs. | 
 **asPaths** | **[]string** | AS path filters, expressed as a space-separated list of ASNs. Repeat the parameter to filter by multiple AS paths. | 
 **rpkiStatuses** | [**[]BgpRpkiStatus**](BgpRpkiStatus.md) | RPKI status filters. | 
 **updateType** | [**[]BgpUpdateType**](BgpUpdateType.md) | BGP update type filters. | 
 **monitorIds** | **[]string** | BGP monitor ID filters. Repeat the parameter to filter by multiple monitors. Get &#x60;monitorId&#x60; from the &#x60;/monitors&#x60; endpoint. | 
 **communities** | **[]string** | BGP community filters. Repeat the parameter to filter by multiple communities. | 

### Return type

[**BgpUpdates**](BgpUpdates.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)

