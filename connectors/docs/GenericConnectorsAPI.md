# GenericConnectorsAPI

All URIs are relative to *https://api.thousandeyes.com/v7*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateGenericConnector**](GenericConnectorsAPI.md#CreateGenericConnector) | **Post** /connectors/generic | Create connector
[**DeleteGenericConnector**](GenericConnectorsAPI.md#DeleteGenericConnector) | **Delete** /connectors/generic/{id} | Delete connector
[**GetGenericConnector**](GenericConnectorsAPI.md#GetGenericConnector) | **Get** /connectors/generic/{id} | Retrieve connector
[**GetGenericConnectors**](GenericConnectorsAPI.md#GetGenericConnectors) | **Get** /connectors/generic | List connectors
[**ListGenericConnectorOperations**](GenericConnectorsAPI.md#ListGenericConnectorOperations) | **Get** /connectors/generic/{id}/operations | List operation IDs for a connector
[**SetGenericConnectorOperations**](GenericConnectorsAPI.md#SetGenericConnectorOperations) | **Put** /connectors/generic/{id}/operations | Assign operations to a connector
[**UpdateGenericConnector**](GenericConnectorsAPI.md#UpdateGenericConnector) | **Put** /connectors/generic/{id} | Update connector



## CreateGenericConnector

> GenericConnector CreateGenericConnector().GenericConnector(genericConnector).Aid(aid).Execute()

Create connector

Creates a new connector.

### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/connectors"
)

func main() {
	genericConnector := *connectors.NewGenericConnector(connectors.ConnectorType("generic"), "Cisco Slack", "https://hooks.slack.com/services/abc/xyz") // GenericConnector | 
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*connectors.GenericConnectorsAPIService)(&apiClient.Common)

	resp, r, err := api.CreateGenericConnector().GenericConnector(genericConnector).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GenericConnectorsAPI.CreateGenericConnector`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `CreateGenericConnector`: GenericConnector
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `GenericConnectorsAPI.CreateGenericConnector`: %v\n", string(respJSON))
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a ApiCreateGenericConnectorRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **genericConnector** | [**GenericConnector**](GenericConnector.md) |  | 
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**GenericConnector**](GenericConnector.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## DeleteGenericConnector

> DeleteGenericConnector(id).Aid(aid).Execute()

Delete connector

Deletes the connector specified by ID.

### Example

```go
package main

import (
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/connectors"
)

func main() {
	id := "cb1b8033-ea2d-4e9b-a920-fe87850693cf" // string | The connector ID.
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*connectors.GenericConnectorsAPIService)(&apiClient.Common)

	r, err := api.DeleteGenericConnector(id).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GenericConnectorsAPI.DeleteGenericConnector`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**id** | **string** | The connector ID. | 

### Other Parameters

Other parameters are passed through a pointer to a ApiDeleteGenericConnectorRequest struct via the builder pattern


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


## GetGenericConnector

> GenericConnector GetGenericConnector(id).Aid(aid).Execute()

Retrieve connector

Retrieves details of a connector by its ID.

### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/connectors"
)

func main() {
	id := "cb1b8033-ea2d-4e9b-a920-fe87850693cf" // string | The connector ID.
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*connectors.GenericConnectorsAPIService)(&apiClient.Common)

	resp, r, err := api.GetGenericConnector(id).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GenericConnectorsAPI.GetGenericConnector`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `GetGenericConnector`: GenericConnector
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `GenericConnectorsAPI.GetGenericConnector`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**id** | **string** | The connector ID. | 

### Other Parameters

Other parameters are passed through a pointer to a ApiGetGenericConnectorRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**GenericConnector**](GenericConnector.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## GetGenericConnectors

> GenericConnectors GetGenericConnectors().Aid(aid).Execute()

List connectors

Returns a list of connectors in the specified account group. If no account group is specified, the user’s default account group is used.

### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/connectors"
)

func main() {
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*connectors.GenericConnectorsAPIService)(&apiClient.Common)

	resp, r, err := api.GetGenericConnectors().Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GenericConnectorsAPI.GetGenericConnectors`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `GetGenericConnectors`: GenericConnectors
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `GenericConnectorsAPI.GetGenericConnectors`: %v\n", string(respJSON))
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a ApiGetGenericConnectorsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**GenericConnectors**](GenericConnectors.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## ListGenericConnectorOperations

> Assignments ListGenericConnectorOperations(id).Aid(aid).Execute()

List operation IDs for a connector

Returns a list of operation IDs assigned to a connector.

### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/connectors"
)

func main() {
	id := "cb1b8033-ea2d-4e9b-a920-fe87850693cf" // string | The connector ID.
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*connectors.GenericConnectorsAPIService)(&apiClient.Common)

	resp, r, err := api.ListGenericConnectorOperations(id).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GenericConnectorsAPI.ListGenericConnectorOperations`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `ListGenericConnectorOperations`: Assignments
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `GenericConnectorsAPI.ListGenericConnectorOperations`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**id** | **string** | The connector ID. | 

### Other Parameters

Other parameters are passed through a pointer to a ApiListGenericConnectorOperationsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**Assignments**](Assignments.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## SetGenericConnectorOperations

> Assignments SetGenericConnectorOperations(id).RequestBody(requestBody).Aid(aid).Execute()

Assign operations to a connector

Assigns operations to a connector. This replaces any existing assignments.

### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/connectors"
)

func main() {
	id := "cb1b8033-ea2d-4e9b-a920-fe87850693cf" // string | The connector ID.
	requestBody := []string{"Property_example"} // []string | List of operation IDs to assign to the connector.
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*connectors.GenericConnectorsAPIService)(&apiClient.Common)

	resp, r, err := api.SetGenericConnectorOperations(id).RequestBody(requestBody).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GenericConnectorsAPI.SetGenericConnectorOperations`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `SetGenericConnectorOperations`: Assignments
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `GenericConnectorsAPI.SetGenericConnectorOperations`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**id** | **string** | The connector ID. | 

### Other Parameters

Other parameters are passed through a pointer to a ApiSetGenericConnectorOperationsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **requestBody** | **[]string** | List of operation IDs to assign to the connector. | 
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**Assignments**](Assignments.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## UpdateGenericConnector

> GenericConnector UpdateGenericConnector(id).GenericConnector(genericConnector).Aid(aid).Execute()

Update connector

Updates the connector specified by ID.

### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/connectors"
)

func main() {
	id := "cb1b8033-ea2d-4e9b-a920-fe87850693cf" // string | The connector ID.
	genericConnector := *connectors.NewGenericConnector(connectors.ConnectorType("generic"), "Cisco Slack", "https://hooks.slack.com/services/abc/xyz") // GenericConnector | 
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*connectors.GenericConnectorsAPIService)(&apiClient.Common)

	resp, r, err := api.UpdateGenericConnector(id).GenericConnector(genericConnector).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GenericConnectorsAPI.UpdateGenericConnector`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `UpdateGenericConnector`: GenericConnector
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `GenericConnectorsAPI.UpdateGenericConnector`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**id** | **string** | The connector ID. | 

### Other Parameters

Other parameters are passed through a pointer to a ApiUpdateGenericConnectorRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **genericConnector** | [**GenericConnector**](GenericConnector.md) |  | 
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**GenericConnector**](GenericConnector.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)

