# UserEventsAPI

All URIs are relative to *https://api.thousandeyes.com/v7*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetUserEvents**](UserEventsAPI.md#GetUserEvents) | **Get** /audit-user-events | List activity log events



## GetUserEvents

> AuditUserEvents GetUserEvents().Aid(aid).UseAllPermittedAids(useAllPermittedAids).Window(window).StartDate(startDate).EndDate(endDate).Cursor(cursor).Execute()

List activity log events

Returns a list of activity log events in the current account group. 

If `useAllPermittedAids=true` query parameter is passed and the user has permission `View activity log for all users in account group` the logs returned include events across all the account groups they belong to.

For more information about changing the account group context, see [Account Context](https://developer.thousandeyes.com/v7/#/accountcontext).

### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
    "time"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/administrative"
)

func main() {
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)
	useAllPermittedAids := false // bool | Set to `true` to load data from all accounts the user has access to. (optional) (default to false)
	window := "12h" // string | A dynamic time interval up to the current time of the request. Specify the interval as a number followed by a type: `s` for seconds, `m` for minutes, `h` for hours, `d` for days, and `w` for weeks. For a precise date range, use `startDate` and `endDate`. (optional)
	startDate := time.Now() // time.Time | Use with the `endDate` parameter. Include the complete time (hours, minutes, and seconds) in UTC time zone, following the ISO 8601 date-time format. See the example for reference. Please note that this parameter can't be used with `window`. (optional)
	endDate := time.Now() // time.Time | Defaults to current time the request is made. Use with the `startDate` parameter. Include the complete time (hours, minutes, and seconds) in UTC time zone, following the ISO 8601 date-time format. See the example for reference. Please note that this parameter can't be used with `window`. (optional)
	cursor := "cursor_example" // string | (Optional) Opaque cursor used for pagination. Clients should use `next` value from `_links` instead of this parameter. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*administrative.UserEventsAPIService)(&apiClient.Common)

	resp, r, err := api.GetUserEvents().Aid(aid).UseAllPermittedAids(useAllPermittedAids).Window(window).StartDate(startDate).EndDate(endDate).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UserEventsAPI.GetUserEvents`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `GetUserEvents`: AuditUserEvents
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `UserEventsAPI.GetUserEvents`: %v\n", string(respJSON))
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a ApiGetUserEventsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 
 **useAllPermittedAids** | **bool** | Set to &#x60;true&#x60; to load data from all accounts the user has access to. | [default to false]
 **window** | **string** | A dynamic time interval up to the current time of the request. Specify the interval as a number followed by a type: &#x60;s&#x60; for seconds, &#x60;m&#x60; for minutes, &#x60;h&#x60; for hours, &#x60;d&#x60; for days, and &#x60;w&#x60; for weeks. For a precise date range, use &#x60;startDate&#x60; and &#x60;endDate&#x60;. | 
 **startDate** | **time.Time** | Use with the &#x60;endDate&#x60; parameter. Include the complete time (hours, minutes, and seconds) in UTC time zone, following the ISO 8601 date-time format. See the example for reference. Please note that this parameter can&#39;t be used with &#x60;window&#x60;. | 
 **endDate** | **time.Time** | Defaults to current time the request is made. Use with the &#x60;startDate&#x60; parameter. Include the complete time (hours, minutes, and seconds) in UTC time zone, following the ISO 8601 date-time format. See the example for reference. Please note that this parameter can&#39;t be used with &#x60;window&#x60;. | 
 **cursor** | **string** | (Optional) Opaque cursor used for pagination. Clients should use &#x60;next&#x60; value from &#x60;_links&#x60; instead of this parameter. | 

### Return type

[**AuditUserEvents**](AuditUserEvents.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)

