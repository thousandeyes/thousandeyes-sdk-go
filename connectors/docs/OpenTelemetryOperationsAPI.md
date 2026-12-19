# OpenTelemetryOperationsAPI

All URIs are relative to *https://api.thousandeyes.com/v7*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateOpenTelemetryOperation**](OpenTelemetryOperationsAPI.md#CreateOpenTelemetryOperation) | **Post** /operations/opentelemetry | Create OpenTelemetry Operation
[**DeleteOpenTelemetryOperation**](OpenTelemetryOperationsAPI.md#DeleteOpenTelemetryOperation) | **Delete** /operations/opentelemetry/{id} | Delete OpenTelemetry Operation
[**GetOpenTelemetryOperation**](OpenTelemetryOperationsAPI.md#GetOpenTelemetryOperation) | **Get** /operations/opentelemetry/{id} | Retrieve OpenTelemetry Operation
[**GetOpenTelemetryOperations**](OpenTelemetryOperationsAPI.md#GetOpenTelemetryOperations) | **Get** /operations/opentelemetry | List OpenTelemetry Operations
[**UpdateOpenTelemetryOperation**](OpenTelemetryOperationsAPI.md#UpdateOpenTelemetryOperation) | **Put** /operations/opentelemetry/{id} | Replace OpenTelemetry Operation



## CreateOpenTelemetryOperation

> OpenTelemetryOperation CreateOpenTelemetryOperation().OpenTelemetryOperation(openTelemetryOperation).Aid(aid).Execute()

Create OpenTelemetry Operation

Creates an OpenTelemetry operation.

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
	openTelemetryOperation := connectors.OpenTelemetryOperation{OpenTelemetryLogOperation: connectors.OpenTelemetryLogOperation{OpenTelemetryLogV2Operation: connectors.NewOpenTelemetryLogV2Operation("LogV2 export", false, "log", "v2", *connectors.NewOpenTelemetryLogV2Input([]connectors.OpenTelemetryLogV2Source{connectors.OpenTelemetryLogV2Source("activity-log")}))}} // OpenTelemetryOperation |
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*connectors.OpenTelemetryOperationsAPIService)(&apiClient.Common)

	resp, r, err := api.CreateOpenTelemetryOperation().OpenTelemetryOperation(openTelemetryOperation).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OpenTelemetryOperationsAPI.CreateOpenTelemetryOperation`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `CreateOpenTelemetryOperation`: OpenTelemetryOperation
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `OpenTelemetryOperationsAPI.CreateOpenTelemetryOperation`: %v\n", string(respJSON))
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a ApiCreateOpenTelemetryOperationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **openTelemetryOperation** | [**OpenTelemetryOperation**](OpenTelemetryOperation.md) |  |
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. |

### Return type

[**OpenTelemetryOperation**](OpenTelemetryOperation.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/hal+json, application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## DeleteOpenTelemetryOperation

> DeleteOpenTelemetryOperation(id).Aid(aid).Execute()

Delete OpenTelemetry Operation

Deletes the OpenTelemetry operation specified by ID. The associated connector is retained.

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
	id := "cb1b8033-ea2d-4e9b-a920-fe87850693cf" // string | The operation ID.
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*connectors.OpenTelemetryOperationsAPIService)(&apiClient.Common)

	r, err := api.DeleteOpenTelemetryOperation(id).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OpenTelemetryOperationsAPI.DeleteOpenTelemetryOperation`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**id** | **string** | The operation ID. |

### Other Parameters

Other parameters are passed through a pointer to a ApiDeleteOpenTelemetryOperationRequest struct via the builder pattern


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


## GetOpenTelemetryOperation

> OpenTelemetryOperation GetOpenTelemetryOperation(id).Aid(aid).Execute()

Retrieve OpenTelemetry Operation

Returns the OpenTelemetry operation specified by ID.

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
	id := "cb1b8033-ea2d-4e9b-a920-fe87850693cf" // string | The operation ID.
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*connectors.OpenTelemetryOperationsAPIService)(&apiClient.Common)

	resp, r, err := api.GetOpenTelemetryOperation(id).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OpenTelemetryOperationsAPI.GetOpenTelemetryOperation`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `GetOpenTelemetryOperation`: OpenTelemetryOperation
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `OpenTelemetryOperationsAPI.GetOpenTelemetryOperation`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**id** | **string** | The operation ID. |

### Other Parameters

Other parameters are passed through a pointer to a ApiGetOpenTelemetryOperationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. |

### Return type

[**OpenTelemetryOperation**](OpenTelemetryOperation.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/hal+json, application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## GetOpenTelemetryOperations

> OpenTelemetryOperations GetOpenTelemetryOperations().Aid(aid).Execute()

List OpenTelemetry Operations

Returns all OpenTelemetry operations in the account group, including disabled and unassigned operations.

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

	api := (*connectors.OpenTelemetryOperationsAPIService)(&apiClient.Common)

	resp, r, err := api.GetOpenTelemetryOperations().Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OpenTelemetryOperationsAPI.GetOpenTelemetryOperations`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `GetOpenTelemetryOperations`: OpenTelemetryOperations
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `OpenTelemetryOperationsAPI.GetOpenTelemetryOperations`: %v\n", string(respJSON))
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a ApiGetOpenTelemetryOperationsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. |

### Return type

[**OpenTelemetryOperations**](OpenTelemetryOperations.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/hal+json, application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## UpdateOpenTelemetryOperation

> OpenTelemetryOperation UpdateOpenTelemetryOperation(id).OpenTelemetryOperation(openTelemetryOperation).Aid(aid).Execute()

Replace OpenTelemetry Operation

Replaces the OpenTelemetry operation specified by ID. Omitted optional settings are reset.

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
	id := "cb1b8033-ea2d-4e9b-a920-fe87850693cf" // string | The operation ID.
	openTelemetryOperation := connectors.OpenTelemetryOperation{OpenTelemetryLogOperation: connectors.OpenTelemetryLogOperation{OpenTelemetryLogV2Operation: connectors.NewOpenTelemetryLogV2Operation("LogV2 export", false, "log", "v2", *connectors.NewOpenTelemetryLogV2Input([]connectors.OpenTelemetryLogV2Source{connectors.OpenTelemetryLogV2Source("activity-log")}))}} // OpenTelemetryOperation |
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*connectors.OpenTelemetryOperationsAPIService)(&apiClient.Common)

	resp, r, err := api.UpdateOpenTelemetryOperation(id).OpenTelemetryOperation(openTelemetryOperation).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OpenTelemetryOperationsAPI.UpdateOpenTelemetryOperation`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `UpdateOpenTelemetryOperation`: OpenTelemetryOperation
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `OpenTelemetryOperationsAPI.UpdateOpenTelemetryOperation`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**id** | **string** | The operation ID. |

### Other Parameters

Other parameters are passed through a pointer to a ApiUpdateOpenTelemetryOperationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **openTelemetryOperation** | [**OpenTelemetryOperation**](OpenTelemetryOperation.md) |  |
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. |

### Return type

[**OpenTelemetryOperation**](OpenTelemetryOperation.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/hal+json, application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)
