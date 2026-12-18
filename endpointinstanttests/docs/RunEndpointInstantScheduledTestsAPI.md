# RunEndpointInstantScheduledTestsAPI

All URIs are relative to *https://api.thousandeyes.com/v7*

Method | HTTP request | Description
------------- | ------------- | -------------
[**RunEndpointScheduledInstantTest**](RunEndpointInstantScheduledTestsAPI.md#RunEndpointScheduledInstantTest) | **Post** /endpoint/tests/scheduled-tests/{testId}/run | Run endpoint instant scheduled test



## RunEndpointScheduledInstantTest

> EndpointRunScheduledInstantTestResult RunEndpointScheduledInstantTest(testId).Aid(aid).Execute()

Run endpoint instant scheduled test

Runs an existing endpoint instant scheduled test in ThousandEyes.

### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/endpointinstanttests"
)

func main() {
	testId := "765231567" // string | ID of the endpoint instant scheduled test to rerun
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*endpointinstanttests.RunEndpointInstantScheduledTestsAPIService)(&apiClient.Common)

	resp, r, err := api.RunEndpointScheduledInstantTest(testId).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RunEndpointInstantScheduledTestsAPI.RunEndpointScheduledInstantTest`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `RunEndpointScheduledInstantTest`: EndpointRunScheduledInstantTestResult
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `RunEndpointInstantScheduledTestsAPI.RunEndpointScheduledInstantTest`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**testId** | **string** | ID of the endpoint instant scheduled test to rerun | 

### Other Parameters

Other parameters are passed through a pointer to a ApiRunEndpointScheduledInstantTestRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**EndpointRunScheduledInstantTestResult**](EndpointRunScheduledInstantTestResult.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)

