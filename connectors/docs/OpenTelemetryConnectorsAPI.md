# OpenTelemetryConnectorsAPI

All URIs are relative to *https://api.thousandeyes.com/v7*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateOpenTelemetryConnector**](OpenTelemetryConnectorsAPI.md#CreateOpenTelemetryConnector) | **Post** /connectors/opentelemetry | Create OpenTelemetry Connector
[**DeleteOpenTelemetryConnector**](OpenTelemetryConnectorsAPI.md#DeleteOpenTelemetryConnector) | **Delete** /connectors/opentelemetry/{id} | Delete OpenTelemetry Connector
[**GetOpenTelemetryConnector**](OpenTelemetryConnectorsAPI.md#GetOpenTelemetryConnector) | **Get** /connectors/opentelemetry/{id} | Retrieve OpenTelemetry Connector
[**GetOpenTelemetryConnectors**](OpenTelemetryConnectorsAPI.md#GetOpenTelemetryConnectors) | **Get** /connectors/opentelemetry | List OpenTelemetry Connectors
[**ListOpenTelemetryConnectorOperations**](OpenTelemetryConnectorsAPI.md#ListOpenTelemetryConnectorOperations) | **Get** /connectors/opentelemetry/{id}/operations | Retrieve the assigned operation
[**SetOpenTelemetryConnectorOperations**](OpenTelemetryConnectorsAPI.md#SetOpenTelemetryConnectorOperations) | **Put** /connectors/opentelemetry/{id}/operations | Replace assigned Operation
[**UpdateOpenTelemetryConnector**](OpenTelemetryConnectorsAPI.md#UpdateOpenTelemetryConnector) | **Put** /connectors/opentelemetry/{id} | Update OpenTelemetry Connector



## CreateOpenTelemetryConnector

> OpenTelemetryConnector CreateOpenTelemetryConnector().OpenTelemetryConnector(openTelemetryConnector).Aid(aid).Execute()

Create OpenTelemetry Connector

Creates an OpenTelemetry connector.

**Required permissions**

For access requirements that apply to all API operations, see [API access and permissions](https://developer.cisco.com/docs/thousandeyes/v7/authentication/#api-access-and-permissions).

This operation requires the *Edit connectors and operations* permission (`INTEGRATIONS_ALL_UPDATE`).

This operation is unavailable when the `READ_ONLY` restriction applies.

If a permission required for the request is missing, the API returns `403 Forbidden`.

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
	openTelemetryConnector := *connectors.NewOpenTelemetryConnector(connectors.OpenTelemetryConnectorType("opentelemetry"), "OTLP export", "https://collector.example.com/v1/metrics", connectors.OpenTelemetryTransport("http")) // OpenTelemetryConnector |
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*connectors.OpenTelemetryConnectorsAPIService)(&apiClient.Common)

	resp, r, err := api.CreateOpenTelemetryConnector().OpenTelemetryConnector(openTelemetryConnector).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OpenTelemetryConnectorsAPI.CreateOpenTelemetryConnector`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `CreateOpenTelemetryConnector`: OpenTelemetryConnector
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `OpenTelemetryConnectorsAPI.CreateOpenTelemetryConnector`: %v\n", string(respJSON))
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a ApiCreateOpenTelemetryConnectorRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **openTelemetryConnector** | [**OpenTelemetryConnector**](OpenTelemetryConnector.md) |  |
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. |

### Return type

[**OpenTelemetryConnector**](OpenTelemetryConnector.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/hal+json, application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## DeleteOpenTelemetryConnector

> DeleteOpenTelemetryConnector(id).Aid(aid).Execute()

Delete OpenTelemetry Connector

Deletes the OpenTelemetry connector specified by ID.

**Required permissions**

For access requirements that apply to all API operations, see [API access and permissions](https://developer.cisco.com/docs/thousandeyes/v7/authentication/#api-access-and-permissions).

This operation requires the *Edit connectors and operations* permission (`INTEGRATIONS_ALL_UPDATE`).

This operation is unavailable when the `READ_ONLY` restriction applies.

If a permission required for the request is missing, the API returns `403 Forbidden`.

The associated operation is retained.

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

	api := (*connectors.OpenTelemetryConnectorsAPIService)(&apiClient.Common)

	r, err := api.DeleteOpenTelemetryConnector(id).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OpenTelemetryConnectorsAPI.DeleteOpenTelemetryConnector`: %v\n", err)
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

Other parameters are passed through a pointer to a ApiDeleteOpenTelemetryConnectorRequest struct via the builder pattern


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

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## GetOpenTelemetryConnector

> OpenTelemetryConnector GetOpenTelemetryConnector(id).Aid(aid).Execute()

Retrieve OpenTelemetry Connector

Returns the OpenTelemetry connector specified by ID.

**Required permissions**

For access requirements that apply to all API operations, see [API access and permissions](https://developer.cisco.com/docs/thousandeyes/v7/authentication/#api-access-and-permissions).

This operation requires the *View connectors and operations* permission (`INTEGRATIONS_ALL_READ`).

If a permission required for the request is missing, the API returns `403 Forbidden`.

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

	api := (*connectors.OpenTelemetryConnectorsAPIService)(&apiClient.Common)

	resp, r, err := api.GetOpenTelemetryConnector(id).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OpenTelemetryConnectorsAPI.GetOpenTelemetryConnector`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `GetOpenTelemetryConnector`: OpenTelemetryConnector
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `OpenTelemetryConnectorsAPI.GetOpenTelemetryConnector`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**id** | **string** | The connector ID. |

### Other Parameters

Other parameters are passed through a pointer to a ApiGetOpenTelemetryConnectorRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. |

### Return type

[**OpenTelemetryConnector**](OpenTelemetryConnector.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/hal+json, application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## GetOpenTelemetryConnectors

> OpenTelemetryConnectors GetOpenTelemetryConnectors().Aid(aid).Execute()

List OpenTelemetry Connectors

Returns a list of OpenTelemetry connectors.

**Required permissions**

For access requirements that apply to all API operations, see [API access and permissions](https://developer.cisco.com/docs/thousandeyes/v7/authentication/#api-access-and-permissions).

This operation requires the *View connectors and operations* permission (`INTEGRATIONS_ALL_READ`).

If a permission required for the request is missing, the API returns `403 Forbidden`.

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

	api := (*connectors.OpenTelemetryConnectorsAPIService)(&apiClient.Common)

	resp, r, err := api.GetOpenTelemetryConnectors().Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OpenTelemetryConnectorsAPI.GetOpenTelemetryConnectors`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `GetOpenTelemetryConnectors`: OpenTelemetryConnectors
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `OpenTelemetryConnectorsAPI.GetOpenTelemetryConnectors`: %v\n", string(respJSON))
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a ApiGetOpenTelemetryConnectorsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. |

### Return type

[**OpenTelemetryConnectors**](OpenTelemetryConnectors.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/hal+json, application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## ListOpenTelemetryConnectorOperations

> OperationAssignments ListOpenTelemetryConnectorOperations(id).Aid(aid).Execute()

Retrieve the assigned operation

Returns the operation assigned to the connector, if any.

**Required permissions**

For access requirements that apply to all API operations, see [API access and permissions](https://developer.cisco.com/docs/thousandeyes/v7/authentication/#api-access-and-permissions).

This operation requires the *View connectors and operations* permission (`INTEGRATIONS_ALL_READ`).

If a permission required for the request is missing, the API returns `403 Forbidden`.

Use `operations` for typed operation references. The deprecated `items` field contains IDs for compatibility with existing clients.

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

	api := (*connectors.OpenTelemetryConnectorsAPIService)(&apiClient.Common)

	resp, r, err := api.ListOpenTelemetryConnectorOperations(id).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OpenTelemetryConnectorsAPI.ListOpenTelemetryConnectorOperations`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `ListOpenTelemetryConnectorOperations`: OperationAssignments
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `OpenTelemetryConnectorsAPI.ListOpenTelemetryConnectorOperations`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**id** | **string** | The connector ID. |

### Other Parameters

Other parameters are passed through a pointer to a ApiListOpenTelemetryConnectorOperationsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. |

### Return type

[**OperationAssignments**](OperationAssignments.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/hal+json, application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## SetOpenTelemetryConnectorOperations

> OperationAssignments SetOpenTelemetryConnectorOperations(id).RequestBody(requestBody).Aid(aid).Execute()

Replace assigned Operation

Assigns an operation to the connector, replacing any existing assignment.

**Required permissions**

For access requirements that apply to all API operations, see [API access and permissions](https://developer.cisco.com/docs/thousandeyes/v7/authentication/#api-access-and-permissions).

This operation requires the *Edit connectors and operations* permission (`INTEGRATIONS_ALL_UPDATE`).

This operation is unavailable when the `READ_ONLY` restriction applies.

If a permission required for the request is missing, the API returns `403 Forbidden`.

An empty list removes the assignment. Assignment changes leave enabled unchanged. Unassigned operations do not export data.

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
	requestBody := []string{"cb1b8033-ea2d-4e9b-a920-fe87850693cf"} // []string |
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*connectors.OpenTelemetryConnectorsAPIService)(&apiClient.Common)

	resp, r, err := api.SetOpenTelemetryConnectorOperations(id).RequestBody(requestBody).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OpenTelemetryConnectorsAPI.SetOpenTelemetryConnectorOperations`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `SetOpenTelemetryConnectorOperations`: OperationAssignments
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `OpenTelemetryConnectorsAPI.SetOpenTelemetryConnectorOperations`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**id** | **string** | The connector ID. |

### Other Parameters

Other parameters are passed through a pointer to a ApiSetOpenTelemetryConnectorOperationsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **requestBody** | **[]string** |  |
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. |

### Return type

[**OperationAssignments**](OperationAssignments.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/hal+json, application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## UpdateOpenTelemetryConnector

> OpenTelemetryConnector UpdateOpenTelemetryConnector(id).OpenTelemetryConnector(openTelemetryConnector).Aid(aid).Execute()

Update OpenTelemetry Connector

Updates the OpenTelemetry connector specified by ID.

**Required permissions**

For access requirements that apply to all API operations, see [API access and permissions](https://developer.cisco.com/docs/thousandeyes/v7/authentication/#api-access-and-permissions).

This operation requires the *Edit connectors and operations* permission (`INTEGRATIONS_ALL_UPDATE`).

This operation is unavailable when the `READ_ONLY` restriction applies.

If a permission required for the request is missing, the API returns `403 Forbidden`.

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
	openTelemetryConnector := *connectors.NewOpenTelemetryConnector(connectors.OpenTelemetryConnectorType("opentelemetry"), "OTLP export", "https://collector.example.com/v1/metrics", connectors.OpenTelemetryTransport("http")) // OpenTelemetryConnector |
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*connectors.OpenTelemetryConnectorsAPIService)(&apiClient.Common)

	resp, r, err := api.UpdateOpenTelemetryConnector(id).OpenTelemetryConnector(openTelemetryConnector).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OpenTelemetryConnectorsAPI.UpdateOpenTelemetryConnector`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `UpdateOpenTelemetryConnector`: OpenTelemetryConnector
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `OpenTelemetryConnectorsAPI.UpdateOpenTelemetryConnector`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**id** | **string** | The connector ID. |

### Other Parameters

Other parameters are passed through a pointer to a ApiUpdateOpenTelemetryConnectorRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **openTelemetryConnector** | [**OpenTelemetryConnector**](OpenTelemetryConnector.md) |  |
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. |

### Return type

[**OpenTelemetryConnector**](OpenTelemetryConnector.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/hal+json, application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)
