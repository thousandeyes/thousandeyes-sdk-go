# SplunkHECConnectorsAPI

All URIs are relative to *https://api.thousandeyes.com/v7*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateSplunkHecConnector**](SplunkHECConnectorsAPI.md#CreateSplunkHecConnector) | **Post** /connectors/splunk-hec | Create Splunk HEC Connector
[**DeleteSplunkHecConnector**](SplunkHECConnectorsAPI.md#DeleteSplunkHecConnector) | **Delete** /connectors/splunk-hec/{id} | Delete Splunk HEC Connector
[**GetSplunkHecConnector**](SplunkHECConnectorsAPI.md#GetSplunkHecConnector) | **Get** /connectors/splunk-hec/{id} | Retrieve Splunk HEC Connector
[**GetSplunkHecConnectors**](SplunkHECConnectorsAPI.md#GetSplunkHecConnectors) | **Get** /connectors/splunk-hec | List Splunk HEC Connectors
[**ListSplunkHecConnectorOperations**](SplunkHECConnectorsAPI.md#ListSplunkHecConnectorOperations) | **Get** /connectors/splunk-hec/{id}/operations | Retrieve the assigned operation
[**SetSplunkHecConnectorOperations**](SplunkHECConnectorsAPI.md#SetSplunkHecConnectorOperations) | **Put** /connectors/splunk-hec/{id}/operations | Replace assigned Operation
[**UpdateSplunkHecConnector**](SplunkHECConnectorsAPI.md#UpdateSplunkHecConnector) | **Put** /connectors/splunk-hec/{id} | Update Splunk HEC Connector



## CreateSplunkHecConnector

> SplunkHecConnector CreateSplunkHecConnector().SplunkHecConnector(splunkHecConnector).Aid(aid).Execute()

Create Splunk HEC Connector

Creates a Splunk HEC connector.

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
	splunkHecConnector := *connectors.NewSplunkHecConnector(connectors.SplunkHecConnectorType("splunk-hec"), "Splunk HEC export", "https://splunk.example.com:8088/services/collector", *connectors.NewSplunkHecTokenAuthentication("splunk-hec-token", "*****")) // SplunkHecConnector |
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*connectors.SplunkHECConnectorsAPIService)(&apiClient.Common)

	resp, r, err := api.CreateSplunkHecConnector().SplunkHecConnector(splunkHecConnector).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SplunkHECConnectorsAPI.CreateSplunkHecConnector`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `CreateSplunkHecConnector`: SplunkHecConnector
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `SplunkHECConnectorsAPI.CreateSplunkHecConnector`: %v\n", string(respJSON))
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a ApiCreateSplunkHecConnectorRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **splunkHecConnector** | [**SplunkHecConnector**](SplunkHecConnector.md) |  |
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. |

### Return type

[**SplunkHecConnector**](SplunkHecConnector.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/hal+json, application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## DeleteSplunkHecConnector

> DeleteSplunkHecConnector(id).Aid(aid).Execute()

Delete Splunk HEC Connector

Deletes the Splunk HEC connector specified by ID.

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

	api := (*connectors.SplunkHECConnectorsAPIService)(&apiClient.Common)

	r, err := api.DeleteSplunkHecConnector(id).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SplunkHECConnectorsAPI.DeleteSplunkHecConnector`: %v\n", err)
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

Other parameters are passed through a pointer to a ApiDeleteSplunkHecConnectorRequest struct via the builder pattern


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


## GetSplunkHecConnector

> SplunkHecConnector GetSplunkHecConnector(id).Aid(aid).Execute()

Retrieve Splunk HEC Connector

Returns the Splunk HEC connector specified by ID.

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

	api := (*connectors.SplunkHECConnectorsAPIService)(&apiClient.Common)

	resp, r, err := api.GetSplunkHecConnector(id).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SplunkHECConnectorsAPI.GetSplunkHecConnector`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `GetSplunkHecConnector`: SplunkHecConnector
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `SplunkHECConnectorsAPI.GetSplunkHecConnector`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**id** | **string** | The connector ID. |

### Other Parameters

Other parameters are passed through a pointer to a ApiGetSplunkHecConnectorRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. |

### Return type

[**SplunkHecConnector**](SplunkHecConnector.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/hal+json, application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## GetSplunkHecConnectors

> SplunkHecConnectors GetSplunkHecConnectors().Aid(aid).Execute()

List Splunk HEC Connectors

Returns a list of Splunk HEC connectors.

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

	api := (*connectors.SplunkHECConnectorsAPIService)(&apiClient.Common)

	resp, r, err := api.GetSplunkHecConnectors().Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SplunkHECConnectorsAPI.GetSplunkHecConnectors`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `GetSplunkHecConnectors`: SplunkHecConnectors
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `SplunkHECConnectorsAPI.GetSplunkHecConnectors`: %v\n", string(respJSON))
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a ApiGetSplunkHecConnectorsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. |

### Return type

[**SplunkHecConnectors**](SplunkHecConnectors.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/hal+json, application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## ListSplunkHecConnectorOperations

> OperationAssignments ListSplunkHecConnectorOperations(id).Aid(aid).Execute()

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

	api := (*connectors.SplunkHECConnectorsAPIService)(&apiClient.Common)

	resp, r, err := api.ListSplunkHecConnectorOperations(id).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SplunkHECConnectorsAPI.ListSplunkHecConnectorOperations`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `ListSplunkHecConnectorOperations`: OperationAssignments
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `SplunkHECConnectorsAPI.ListSplunkHecConnectorOperations`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**id** | **string** | The connector ID. |

### Other Parameters

Other parameters are passed through a pointer to a ApiListSplunkHecConnectorOperationsRequest struct via the builder pattern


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


## SetSplunkHecConnectorOperations

> OperationAssignments SetSplunkHecConnectorOperations(id).RequestBody(requestBody).Aid(aid).Execute()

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

	api := (*connectors.SplunkHECConnectorsAPIService)(&apiClient.Common)

	resp, r, err := api.SetSplunkHecConnectorOperations(id).RequestBody(requestBody).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SplunkHECConnectorsAPI.SetSplunkHecConnectorOperations`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `SetSplunkHecConnectorOperations`: OperationAssignments
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `SplunkHECConnectorsAPI.SetSplunkHecConnectorOperations`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**id** | **string** | The connector ID. |

### Other Parameters

Other parameters are passed through a pointer to a ApiSetSplunkHecConnectorOperationsRequest struct via the builder pattern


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


## UpdateSplunkHecConnector

> SplunkHecConnector UpdateSplunkHecConnector(id).SplunkHecConnector(splunkHecConnector).Aid(aid).Execute()

Update Splunk HEC Connector

Updates the Splunk HEC connector specified by ID.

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
	splunkHecConnector := *connectors.NewSplunkHecConnector(connectors.SplunkHecConnectorType("splunk-hec"), "Splunk HEC export", "https://splunk.example.com:8088/services/collector", *connectors.NewSplunkHecTokenAuthentication("splunk-hec-token", "*****")) // SplunkHecConnector |
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*connectors.SplunkHECConnectorsAPIService)(&apiClient.Common)

	resp, r, err := api.UpdateSplunkHecConnector(id).SplunkHecConnector(splunkHecConnector).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SplunkHECConnectorsAPI.UpdateSplunkHecConnector`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `UpdateSplunkHecConnector`: SplunkHecConnector
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `SplunkHECConnectorsAPI.UpdateSplunkHecConnector`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**id** | **string** | The connector ID. |

### Other Parameters

Other parameters are passed through a pointer to a ApiUpdateSplunkHecConnectorRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **splunkHecConnector** | [**SplunkHecConnector**](SplunkHecConnector.md) |  |
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. |

### Return type

[**SplunkHecConnector**](SplunkHecConnector.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/hal+json, application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)
