# HTTPServerEndpointScheduledTestsAPI

All URIs are relative to *https://api.thousandeyes.com/v7*

Method | HTTP request | Description
------------- | ------------- | -------------
[**BulkDeleteHttpServerEndpointScheduledTests**](HTTPServerEndpointScheduledTestsAPI.md#BulkDeleteHttpServerEndpointScheduledTests) | **Delete** /endpoint/tests/scheduled-tests/http-server | Bulk delete HTTP server endpoint scheduled tests
[**CreateHttpServerEndpointScheduledTest**](HTTPServerEndpointScheduledTestsAPI.md#CreateHttpServerEndpointScheduledTest) | **Post** /endpoint/tests/scheduled-tests/http-server | Create HTTP server endpoint scheduled test
[**DeleteHttpServerEndpointScheduledTest**](HTTPServerEndpointScheduledTestsAPI.md#DeleteHttpServerEndpointScheduledTest) | **Delete** /endpoint/tests/scheduled-tests/http-server/{testId} | Delete HTTP server scheduled test
[**GetHttpServerEndpointScheduledTest**](HTTPServerEndpointScheduledTestsAPI.md#GetHttpServerEndpointScheduledTest) | **Get** /endpoint/tests/scheduled-tests/http-server/{testId} | Retrieves HTTP server endpoint scheduled test
[**GetHttpServerEndpointScheduledTests**](HTTPServerEndpointScheduledTestsAPI.md#GetHttpServerEndpointScheduledTests) | **Get** /endpoint/tests/scheduled-tests/http-server | List HTTP server endpoint scheduled tests
[**UpdateHttpServerEndpointScheduledTest**](HTTPServerEndpointScheduledTestsAPI.md#UpdateHttpServerEndpointScheduledTest) | **Patch** /endpoint/tests/scheduled-tests/http-server/{testId} | Update HTTP server endpoint scheduled test



## BulkDeleteHttpServerEndpointScheduledTests

> EndpointTestBulkDeleteResult BulkDeleteHttpServerEndpointScheduledTests().TestId(testId).Aid(aid).Execute()

Bulk delete HTTP server endpoint scheduled tests

Deletes multiple HTTP server endpoint scheduled tests in one all-or-nothing operation. Missing test IDs are ignored.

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

	api := (*endpointtests.HTTPServerEndpointScheduledTestsAPIService)(&apiClient.Common)

	resp, r, err := api.BulkDeleteHttpServerEndpointScheduledTests().TestId(testId).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HTTPServerEndpointScheduledTestsAPI.BulkDeleteHttpServerEndpointScheduledTests`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `BulkDeleteHttpServerEndpointScheduledTests`: EndpointTestBulkDeleteResult
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `HTTPServerEndpointScheduledTestsAPI.BulkDeleteHttpServerEndpointScheduledTests`: %v\n", string(respJSON))
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a ApiBulkDeleteHttpServerEndpointScheduledTestsRequest struct via the builder pattern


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


## CreateHttpServerEndpointScheduledTest

> EndpointHttpServerTest CreateHttpServerEndpointScheduledTest().EndpointHttpServerTestRequest(endpointHttpServerTestRequest).Aid(aid).Execute()

Create HTTP server endpoint scheduled test

Creates a new HTTP server endpoint test in ThousandEyes, using properties specified in the POST data.
Please note that only users with Account Admin privileges have the authorization to create new tests; regular users are restricted from using POST-based methods.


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
	endpointHttpServerTestRequest := *endpointtests.NewEndpointHttpServerTestRequest("Test name", "https://example.com:443") // EndpointHttpServerTestRequest | 
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*endpointtests.HTTPServerEndpointScheduledTestsAPIService)(&apiClient.Common)

	resp, r, err := api.CreateHttpServerEndpointScheduledTest().EndpointHttpServerTestRequest(endpointHttpServerTestRequest).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HTTPServerEndpointScheduledTestsAPI.CreateHttpServerEndpointScheduledTest`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `CreateHttpServerEndpointScheduledTest`: EndpointHttpServerTest
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `HTTPServerEndpointScheduledTestsAPI.CreateHttpServerEndpointScheduledTest`: %v\n", string(respJSON))
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a ApiCreateHttpServerEndpointScheduledTestRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **endpointHttpServerTestRequest** | [**EndpointHttpServerTestRequest**](EndpointHttpServerTestRequest.md) |  | 
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**EndpointHttpServerTest**](EndpointHttpServerTest.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## DeleteHttpServerEndpointScheduledTest

> DeleteHttpServerEndpointScheduledTest(testId).Aid(aid).Execute()

Delete HTTP server scheduled test

Deletes an HTTP server endpoint scheduled test.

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

	api := (*endpointtests.HTTPServerEndpointScheduledTestsAPIService)(&apiClient.Common)

	r, err := api.DeleteHttpServerEndpointScheduledTest(testId).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HTTPServerEndpointScheduledTestsAPI.DeleteHttpServerEndpointScheduledTest`: %v\n", err)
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

Other parameters are passed through a pointer to a ApiDeleteHttpServerEndpointScheduledTestRequest struct via the builder pattern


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


## GetHttpServerEndpointScheduledTest

> EndpointHttpServerTest GetHttpServerEndpointScheduledTest(testId).Aid(aid).Execute()

Retrieves HTTP server endpoint scheduled test

Retrieves details of an HTTP Server endpoint scheduled test.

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

	api := (*endpointtests.HTTPServerEndpointScheduledTestsAPIService)(&apiClient.Common)

	resp, r, err := api.GetHttpServerEndpointScheduledTest(testId).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HTTPServerEndpointScheduledTestsAPI.GetHttpServerEndpointScheduledTest`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `GetHttpServerEndpointScheduledTest`: EndpointHttpServerTest
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `HTTPServerEndpointScheduledTestsAPI.GetHttpServerEndpointScheduledTest`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**testId** | **string** | Unique ID of endpoint test. | 

### Other Parameters

Other parameters are passed through a pointer to a ApiGetHttpServerEndpointScheduledTestRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**EndpointHttpServerTest**](EndpointHttpServerTest.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## GetHttpServerEndpointScheduledTests

> EndpointHttpServerTests GetHttpServerEndpointScheduledTests().Aid(aid).Execute()

List HTTP server endpoint scheduled tests

Returns a list of agent to server endpoint scheduled tests configured in ThousandEyes. This list does not contain saved events.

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

	api := (*endpointtests.HTTPServerEndpointScheduledTestsAPIService)(&apiClient.Common)

	resp, r, err := api.GetHttpServerEndpointScheduledTests().Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HTTPServerEndpointScheduledTestsAPI.GetHttpServerEndpointScheduledTests`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `GetHttpServerEndpointScheduledTests`: EndpointHttpServerTests
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `HTTPServerEndpointScheduledTestsAPI.GetHttpServerEndpointScheduledTests`: %v\n", string(respJSON))
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a ApiGetHttpServerEndpointScheduledTestsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**EndpointHttpServerTests**](EndpointHttpServerTests.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## UpdateHttpServerEndpointScheduledTest

> EndpointHttpServerTest UpdateHttpServerEndpointScheduledTest(testId).EndpointHttpTestUpdate(endpointHttpTestUpdate).Aid(aid).Execute()

Update HTTP server endpoint scheduled test

Updates an HTTP server scheduled test. Includes support for 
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
	endpointHttpTestUpdate := *endpointtests.NewEndpointHttpTestUpdate() // EndpointHttpTestUpdate | 
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*endpointtests.HTTPServerEndpointScheduledTestsAPIService)(&apiClient.Common)

	resp, r, err := api.UpdateHttpServerEndpointScheduledTest(testId).EndpointHttpTestUpdate(endpointHttpTestUpdate).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HTTPServerEndpointScheduledTestsAPI.UpdateHttpServerEndpointScheduledTest`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `UpdateHttpServerEndpointScheduledTest`: EndpointHttpServerTest
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `HTTPServerEndpointScheduledTestsAPI.UpdateHttpServerEndpointScheduledTest`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**testId** | **string** | Unique ID of endpoint test. | 

### Other Parameters

Other parameters are passed through a pointer to a ApiUpdateHttpServerEndpointScheduledTestRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **endpointHttpTestUpdate** | [**EndpointHttpTestUpdate**](EndpointHttpTestUpdate.md) |  | 
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**EndpointHttpServerTest**](EndpointHttpServerTest.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)

