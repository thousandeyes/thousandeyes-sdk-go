# SplunkHECConnectorsAPI

All URIs are relative to *https://api.thousandeyes.com/v7*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateSplunkHecConnector**](SplunkHECConnectorsAPI.md#CreateSplunkHecConnector) | **Post** /connectors/splunk-hec | Create Splunk HEC Connector
[**DeleteSplunkHecConnector**](SplunkHECConnectorsAPI.md#DeleteSplunkHecConnector) | **Delete** /connectors/splunk-hec/{id} | Delete Splunk HEC Connector
[**GetSplunkHecConnector**](SplunkHECConnectorsAPI.md#GetSplunkHecConnector) | **Get** /connectors/splunk-hec/{id} | Retrieve Splunk HEC Connector
[**GetSplunkHecConnectors**](SplunkHECConnectorsAPI.md#GetSplunkHecConnectors) | **Get** /connectors/splunk-hec | List Splunk HEC Connectors
[**ListSplunkHecConnectorOperations**](SplunkHECConnectorsAPI.md#ListSplunkHecConnectorOperations) | **Get** /connectors/splunk-hec/{id}/operations | List assigned Operation IDs
[**SetSplunkHecConnectorOperations**](SplunkHECConnectorsAPI.md#SetSplunkHecConnectorOperations) | **Put** /connectors/splunk-hec/{id}/operations | Replace assigned Operation
[**UpdateSplunkHecConnector**](SplunkHECConnectorsAPI.md#UpdateSplunkHecConnector) | **Put** /connectors/splunk-hec/{id} | Update Splunk HEC Connector



## CreateSplunkHecConnector

> SplunkHecConnector CreateSplunkHecConnector().SplunkHecConnector(splunkHecConnector).Aid(aid).Execute()

Create Splunk HEC Connector



### Example

```go
package main

import (
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v3/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v3/connectors"
)

func main() {
	splunkHecConnector := *connectors.NewSplunkHecConnector(connectors.SplunkHecConnectorType("splunk-hec"), "Splunk HEC export", "https://splunk.example.com:8088/services/collector", *connectors.NewSplunkHecTokenAuthentication("splunk-hec-token", "*****")) // SplunkHecConnector |
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*connectors.SplunkHECConnectorsAPIService)(&apiClient.Common)

	resp, r, err := api.CreateSplunkHecConnector().SplunkHecConnector(splunkHecConnector).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SplunkHECConnectorsAPI.CreateSplunkHecConnector``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateSplunkHecConnector`: SplunkHecConnector
	json, _ := resp.MarshalJSON()
	fmt.Fprintf(os.Stdout, "Response from `SplunkHECConnectorsAPI.CreateSplunkHecConnector`: %v\n", string(json))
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



### Example

```go
package main

import (
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v3/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v3/connectors"
)

func main() {
	id := "cb1b8033-ea2d-4e9b-a920-fe87850693cf" // string | The connector ID.
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*connectors.SplunkHECConnectorsAPIService)(&apiClient.Common)

	r, err := api.DeleteSplunkHecConnector(id).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SplunkHECConnectorsAPI.DeleteSplunkHecConnector``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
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



### Example

```go
package main

import (
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v3/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v3/connectors"
)

func main() {
	id := "cb1b8033-ea2d-4e9b-a920-fe87850693cf" // string | The connector ID.
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*connectors.SplunkHECConnectorsAPIService)(&apiClient.Common)

	resp, r, err := api.GetSplunkHecConnector(id).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SplunkHECConnectorsAPI.GetSplunkHecConnector``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSplunkHecConnector`: SplunkHecConnector
	json, _ := resp.MarshalJSON()
	fmt.Fprintf(os.Stdout, "Response from `SplunkHECConnectorsAPI.GetSplunkHecConnector`: %v\n", string(json))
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



### Example

```go
package main

import (
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v3/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v3/connectors"
)

func main() {
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*connectors.SplunkHECConnectorsAPIService)(&apiClient.Common)

	resp, r, err := api.GetSplunkHecConnectors().Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SplunkHECConnectorsAPI.GetSplunkHecConnectors``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSplunkHecConnectors`: SplunkHecConnectors
	json, _ := resp.MarshalJSON()
	fmt.Fprintf(os.Stdout, "Response from `SplunkHECConnectorsAPI.GetSplunkHecConnectors`: %v\n", string(json))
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

List assigned Operation IDs



### Example

```go
package main

import (
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v3/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v3/connectors"
)

func main() {
	id := "cb1b8033-ea2d-4e9b-a920-fe87850693cf" // string | The connector ID.
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*connectors.SplunkHECConnectorsAPIService)(&apiClient.Common)

	resp, r, err := api.ListSplunkHecConnectorOperations(id).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SplunkHECConnectorsAPI.ListSplunkHecConnectorOperations``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListSplunkHecConnectorOperations`: OperationAssignments
	json, _ := resp.MarshalJSON()
	fmt.Fprintf(os.Stdout, "Response from `SplunkHECConnectorsAPI.ListSplunkHecConnectorOperations`: %v\n", string(json))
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



### Example

```go
package main

import (
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v3/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v3/connectors"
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
		fmt.Fprintf(os.Stderr, "Error when calling `SplunkHECConnectorsAPI.SetSplunkHecConnectorOperations``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetSplunkHecConnectorOperations`: OperationAssignments
	json, _ := resp.MarshalJSON()
	fmt.Fprintf(os.Stdout, "Response from `SplunkHECConnectorsAPI.SetSplunkHecConnectorOperations`: %v\n", string(json))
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



### Example

```go
package main

import (
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v3/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v3/connectors"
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
		fmt.Fprintf(os.Stderr, "Error when calling `SplunkHECConnectorsAPI.UpdateSplunkHecConnector``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateSplunkHecConnector`: SplunkHecConnector
	json, _ := resp.MarshalJSON()
	fmt.Fprintf(os.Stdout, "Response from `SplunkHECConnectorsAPI.UpdateSplunkHecConnector`: %v\n", string(json))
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
