# AgentToServerEndpointDynamicTestsAPI

All URIs are relative to *https://api.thousandeyes.com/v7*

Method | HTTP request | Description
------------- | ------------- | -------------
[**BulkDeleteAgentToServerEndpointDynamicTests**](AgentToServerEndpointDynamicTestsAPI.md#BulkDeleteAgentToServerEndpointDynamicTests) | **Delete** /endpoint/tests/dynamic-tests/agent-to-server | Bulk delete agent to server endpoint dynamic tests
[**CreateAgentToServerEndpointDynamicTest**](AgentToServerEndpointDynamicTestsAPI.md#CreateAgentToServerEndpointDynamicTest) | **Post** /endpoint/tests/dynamic-tests/agent-to-server | Create endpoint dynamic test
[**DeleteAgentToServerEndpointDynamicTest**](AgentToServerEndpointDynamicTestsAPI.md#DeleteAgentToServerEndpointDynamicTest) | **Delete** /endpoint/tests/dynamic-tests/agent-to-server/{testId} | Delete agent to server dynamic test
[**GetAgentToServerEndpointDynamicTest**](AgentToServerEndpointDynamicTestsAPI.md#GetAgentToServerEndpointDynamicTest) | **Get** /endpoint/tests/dynamic-tests/agent-to-server/{testId} | Retrieve endpoint dynamic test
[**GetAgentToServerEndpointDynamicTests**](AgentToServerEndpointDynamicTestsAPI.md#GetAgentToServerEndpointDynamicTests) | **Get** /endpoint/tests/dynamic-tests/agent-to-server | List endpoint dynamic tests
[**UpdateAgentToServerEndpointDynamicTest**](AgentToServerEndpointDynamicTestsAPI.md#UpdateAgentToServerEndpointDynamicTest) | **Patch** /endpoint/tests/dynamic-tests/agent-to-server/{testId} | Update agent to server dynamic test



## BulkDeleteAgentToServerEndpointDynamicTests

> EndpointTestBulkDeleteResult BulkDeleteAgentToServerEndpointDynamicTests().TestId(testId).Aid(aid).Execute()

Bulk delete agent to server endpoint dynamic tests

Deletes multiple agent to server endpoint dynamic tests in one all-or-nothing operation. Missing test IDs are ignored.

Before any tests are deleted, all found tests are validated to ensure they belong to this test family and can be deleted by the caller or, for partner-owned tests, by the owning partner. If any validation check fails, no tests are deleted.


### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/endpointtests"
)

func main() {
	testId := []string{"4503599627370497", "4503599627370498"} // []string | Endpoint test IDs to delete. Specify this parameter once for each test ID. The request must not contain more than the maximum number of tests supported by the operation. If the limit is exceeded, the `400 Bad Request` response includes the supported maximum in `maximumTestsSupported`.
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*endpointtests.AgentToServerEndpointDynamicTestsAPIService)(&apiClient.Common)

	resp, r, err := api.BulkDeleteAgentToServerEndpointDynamicTests().TestId(testId).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentToServerEndpointDynamicTestsAPI.BulkDeleteAgentToServerEndpointDynamicTests`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `BulkDeleteAgentToServerEndpointDynamicTests`: EndpointTestBulkDeleteResult
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `AgentToServerEndpointDynamicTestsAPI.BulkDeleteAgentToServerEndpointDynamicTests`: %v\n", string(respJSON))
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a ApiBulkDeleteAgentToServerEndpointDynamicTestsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **testId** | **[]string** | Endpoint test IDs to delete. Specify this parameter once for each test ID. The request must not contain more than the maximum number of tests supported by the operation. If the limit is exceeded, the &#x60;400 Bad Request&#x60; response includes the supported maximum in &#x60;maximumTestsSupported&#x60;. | 
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**EndpointTestBulkDeleteResult**](EndpointTestBulkDeleteResult.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## CreateAgentToServerEndpointDynamicTest

> DynamicTest CreateAgentToServerEndpointDynamicTest().DynamicTestRequest(dynamicTestRequest).Aid(aid).Execute()

Create endpoint dynamic test

Create a new endpoint dynamic test in ThousandEyes using properties specified in the POST data.
Please note that only Account Admins have the authorization to create new tests; regular users are restricted from using POST-based methods.


### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/endpointtests"
)

func main() {
	dynamicTestRequest := *endpointtests.NewDynamicTestRequest("webex", "Test name") // DynamicTestRequest | 
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*endpointtests.AgentToServerEndpointDynamicTestsAPIService)(&apiClient.Common)

	resp, r, err := api.CreateAgentToServerEndpointDynamicTest().DynamicTestRequest(dynamicTestRequest).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentToServerEndpointDynamicTestsAPI.CreateAgentToServerEndpointDynamicTest`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `CreateAgentToServerEndpointDynamicTest`: DynamicTest
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `AgentToServerEndpointDynamicTestsAPI.CreateAgentToServerEndpointDynamicTest`: %v\n", string(respJSON))
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a ApiCreateAgentToServerEndpointDynamicTestRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **dynamicTestRequest** | [**DynamicTestRequest**](DynamicTestRequest.md) |  | 
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**DynamicTest**](DynamicTest.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## DeleteAgentToServerEndpointDynamicTest

> DeleteAgentToServerEndpointDynamicTest(testId).Aid(aid).Execute()

Delete agent to server dynamic test

Deletes an agent to server endpoint dynamic test.

### Example

```go
package main

import (
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/endpointtests"
)

func main() {
	testId := "584739201" // string | Unique ID of endpoint test.
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*endpointtests.AgentToServerEndpointDynamicTestsAPIService)(&apiClient.Common)

	r, err := api.DeleteAgentToServerEndpointDynamicTest(testId).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentToServerEndpointDynamicTestsAPI.DeleteAgentToServerEndpointDynamicTest`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**testId** | **string** | Unique ID of endpoint test. | 

### Other Parameters

Other parameters are passed through a pointer to a ApiDeleteAgentToServerEndpointDynamicTestRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

 (empty response body)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## GetAgentToServerEndpointDynamicTest

> DynamicTest GetAgentToServerEndpointDynamicTest(testId).Aid(aid).Execute()

Retrieve endpoint dynamic test

Returns details of an endpoint dynamic test, including test type, name, intervals, targets.

### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/endpointtests"
)

func main() {
	testId := "584739201" // string | Unique ID of endpoint test.
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*endpointtests.AgentToServerEndpointDynamicTestsAPIService)(&apiClient.Common)

	resp, r, err := api.GetAgentToServerEndpointDynamicTest(testId).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentToServerEndpointDynamicTestsAPI.GetAgentToServerEndpointDynamicTest`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `GetAgentToServerEndpointDynamicTest`: DynamicTest
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `AgentToServerEndpointDynamicTestsAPI.GetAgentToServerEndpointDynamicTest`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**testId** | **string** | Unique ID of endpoint test. | 

### Other Parameters

Other parameters are passed through a pointer to a ApiGetAgentToServerEndpointDynamicTestRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**DynamicTest**](DynamicTest.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## GetAgentToServerEndpointDynamicTests

> DynamicTests GetAgentToServerEndpointDynamicTests().Aid(aid).Execute()

List endpoint dynamic tests

Returns a list of all endpoint dynamic tests configured in ThousandEyes. This list does not contain saved events.

**Note**: **Saved Events** are now called **Private Snapshots** in the user interface. This change does not affect API.


### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/endpointtests"
)

func main() {
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*endpointtests.AgentToServerEndpointDynamicTestsAPIService)(&apiClient.Common)

	resp, r, err := api.GetAgentToServerEndpointDynamicTests().Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentToServerEndpointDynamicTestsAPI.GetAgentToServerEndpointDynamicTests`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `GetAgentToServerEndpointDynamicTests`: DynamicTests
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `AgentToServerEndpointDynamicTestsAPI.GetAgentToServerEndpointDynamicTests`: %v\n", string(respJSON))
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a ApiGetAgentToServerEndpointDynamicTestsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**DynamicTests**](DynamicTests.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## UpdateAgentToServerEndpointDynamicTest

> DynamicTest UpdateAgentToServerEndpointDynamicTest(testId).EndpointDynamicTestUpdate(endpointDynamicTestUpdate).Aid(aid).Execute()

Update agent to server dynamic test

Updates an agent to server endpoint dynamic test. Includes support for 
enabling and disabling the test.

### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/endpointtests"
)

func main() {
	testId := "584739201" // string | Unique ID of endpoint test.
	endpointDynamicTestUpdate := *endpointtests.NewEndpointDynamicTestUpdate() // EndpointDynamicTestUpdate | 
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*endpointtests.AgentToServerEndpointDynamicTestsAPIService)(&apiClient.Common)

	resp, r, err := api.UpdateAgentToServerEndpointDynamicTest(testId).EndpointDynamicTestUpdate(endpointDynamicTestUpdate).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentToServerEndpointDynamicTestsAPI.UpdateAgentToServerEndpointDynamicTest`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `UpdateAgentToServerEndpointDynamicTest`: DynamicTest
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `AgentToServerEndpointDynamicTestsAPI.UpdateAgentToServerEndpointDynamicTest`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**testId** | **string** | Unique ID of endpoint test. | 

### Other Parameters

Other parameters are passed through a pointer to a ApiUpdateAgentToServerEndpointDynamicTestRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **endpointDynamicTestUpdate** | [**EndpointDynamicTestUpdate**](EndpointDynamicTestUpdate.md) |  | 
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**DynamicTest**](DynamicTest.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)

