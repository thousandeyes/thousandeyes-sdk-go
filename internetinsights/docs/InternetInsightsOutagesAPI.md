# InternetInsightsOutagesAPI

All URIs are relative to *https://api.thousandeyes.com/v7*

Method | HTTP request | Description
------------- | ------------- | -------------
[**FilterOutages**](InternetInsightsOutagesAPI.md#FilterOutages) | **Post** /internet-insights/outages/filter | List network and application outages
[**GetAppOutage**](InternetInsightsOutagesAPI.md#GetAppOutage) | **Get** /internet-insights/outages/app/{outageId} | Retrieve application outage
[**GetNetworkOutage**](InternetInsightsOutagesAPI.md#GetNetworkOutage) | **Get** /internet-insights/outages/net/{outageId} | Retrieve network outage



## FilterOutages

> ApiOutagesResponse FilterOutages().ApiOutageFilter(apiOutageFilter).Aid(aid).Execute()

List network and application outages

Returns a list of network and application outages using a filter object. Advanced Filter persistance is not currently supported.

<b>Note:</b> Support for pagination will be added in the future.

 ## Samples Queries with Different Filter Permutations

 ### Window
 ```
 curl --location --request POST 'https://api.thousandeyes.com/v7/internet-insights/outages/filter'
--header 'Authorization: Bearer $token
--header 'Accept-Encoding: application/gzip'
--header 'Content-Type: application/json'
--data-raw '{
  "window" : "1d"
  }'
```

### Date Range
```
curl --location --request POST 'https://api.thousandeyes.com/v7/internet-insights/outages/filter'
--header 'Authorization: Bearer $token'
--header 'Content-Type: application/json'
--data-raw '{
    "startDate": "2022-03-01T01:30:00Z",
    "endDate"  : "2022-03-01T23:30:15Z"
  }'
```

### Date Range with Scope
```
curl --location --request POST 'https://api.thousandeyes.com/v7/internet-insights/outages/filter'
--header 'Authorization: Bearer $token'
--header 'Content-Type: application/json'
--data-raw '{
    "startDate": "2022-03-01T01:30:00Z",
    "endDate"  : "2022-03-01T23:30:15Z",
    "outageScope": "with-affected-test"
  }'
```
### Date Range with Network
```
  curl --location --request POST 'https://api.thousandeyes.com/v7/internet-insights/outages/filter'
  --header 'Authorization: Bearer $token'
  --header 'Content-Type: application/json'
  --data-raw '{
      "startDate": "2022-03-01T01:30:00Z",
      "endDate"  : "2022-03-01T23:30:15Z",
      "interfaceNetwork":  ["Telianet"]
    }'
```

### Date Range with Application
```
curl --location --request POST 'https://api.thousandeyes.com/v7/internet-insights/outages/filter'
  --header 'Authorization: Bearer $token'
  --header 'Content-Type: application/json'
  --data-raw '{
      "startDate": "2022-03-01T01:30:00Z",
      "endDate"  : "2022-03-01T23:30:15Z",
      "applicationName": ["Google"]
  }'
```
### Date Range with Provider
```
curl --location --request POST 'https://api.thousandeyes.com/v7/internet-insights/outages/filter'
--header 'Authorization: Bearer $token'
--header 'Content-Type: application/json'
--data-raw '{
      "startDate": "2022-03-01T01:30:00Z",
      "endDate"  : "2022-03-01T23:30:15Z",
      "providerName": ["Century Link", "Microsoft"]
  }'

```
### Date Range with Application and Scope
```
curl --location --request POST 'https://api.thousandeyes.com/v7/internet-insights/outages/filter'
--header 'Authorization: Bearer $token'
--header 'Content-Type: application/json'
--data-raw '{
    "startDate": "2022-03-01T01:30:00Z",
    "endDate"  : "2022-03-01T23:30:15Z",
    "outageScope": "all",
    "applicationName": ["Google"]
}'
```


### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/internetinsights"
)

func main() {
	apiOutageFilter := *internetinsights.NewApiOutageFilter() // ApiOutageFilter | 
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*internetinsights.InternetInsightsOutagesAPIService)(&apiClient.Common)

	resp, r, err := api.FilterOutages().ApiOutageFilter(apiOutageFilter).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InternetInsightsOutagesAPI.FilterOutages`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `FilterOutages`: ApiOutagesResponse
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `InternetInsightsOutagesAPI.FilterOutages`: %v\n", string(respJSON))
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a ApiFilterOutagesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **apiOutageFilter** | [**ApiOutageFilter**](ApiOutageFilter.md) |  | 
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**ApiOutagesResponse**](ApiOutagesResponse.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## GetAppOutage

> ApiApplicationOutageDetails GetAppOutage(outageId).Aid(aid).Execute()

Retrieve application outage

Returns the details of an application outage.


### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/internetinsights"
)

func main() {
	outageId := "F73E24F17E4996923196826A208BB572508A8EB13BEE14B0" // string | 
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*internetinsights.InternetInsightsOutagesAPIService)(&apiClient.Common)

	resp, r, err := api.GetAppOutage(outageId).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InternetInsightsOutagesAPI.GetAppOutage`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `GetAppOutage`: ApiApplicationOutageDetails
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `InternetInsightsOutagesAPI.GetAppOutage`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**outageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a ApiGetAppOutageRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**ApiApplicationOutageDetails**](ApiApplicationOutageDetails.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## GetNetworkOutage

> ApiNetworkOutageDetails GetNetworkOutage(outageId).Aid(aid).Execute()

Retrieve network outage

Returns the details of a network outage.


### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/internetinsights"
)

func main() {
	outageId := "694D8656960F34F76489BCE5E9BCD58EC53027462740D75F" // string | 
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*internetinsights.InternetInsightsOutagesAPIService)(&apiClient.Common)

	resp, r, err := api.GetNetworkOutage(outageId).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InternetInsightsOutagesAPI.GetNetworkOutage`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `GetNetworkOutage`: ApiNetworkOutageDetails
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `InternetInsightsOutagesAPI.GetNetworkOutage`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**outageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a ApiGetNetworkOutageRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**ApiNetworkOutageDetails**](ApiNetworkOutageDetails.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)

