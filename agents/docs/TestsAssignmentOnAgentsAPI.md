# TestsAssignmentOnAgentsAPI

All URIs are relative to *https://api.thousandeyes.com/v7*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AssignTests**](TestsAssignmentOnAgentsAPI.md#AssignTests) | **Post** /agents/{agentId}/tests/assign | Assign tests to an agent
[**OverwriteTests**](TestsAssignmentOnAgentsAPI.md#OverwriteTests) | **Post** /agents/{agentId}/tests/override | Overwrite tests assigned to an agent
[**UnassignTests**](TestsAssignmentOnAgentsAPI.md#UnassignTests) | **Post** /agents/{agentId}/tests/unassign | Unassign tests from an agent



## AssignTests

> AgentDetails AssignTests(agentId).AgentTestsAssignRequest(agentTestsAssignRequest).Aid(aid).Execute()

Assign tests to an agent

Assign tests to a specific Agent. Existing assigned tests are not removed.

**Required permissions**

For access requirements that apply to all API operations, see [API access and permissions](https://developer.cisco.com/docs/thousandeyes/v7/authentication/#api-access-and-permissions).

This operation requires the *Edit tests* permission (`SETTINGS_TESTS_UPDATE`).

**Important notes:**

  * The operation fails if the specified agent does not exist.

  * If any provided test ID is invalid, the entire operation is canceled.

  * Already assigned tests are ignored; other valid tests will be assigned.

  * This operation does not overwrite existing assignments.


### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/agents"
)

func main() {
	agentId := "281474976710706" // string | Unique ID for the Enterprise Agent cluster to add new agents to.
	agentTestsAssignRequest := *agents.NewAgentTestsAssignRequest() // AgentTestsAssignRequest | 
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*agents.TestsAssignmentOnAgentsAPIService)(&apiClient.Common)

	resp, r, err := api.AssignTests(agentId).AgentTestsAssignRequest(agentTestsAssignRequest).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TestsAssignmentOnAgentsAPI.AssignTests`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `AssignTests`: AgentDetails
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `TestsAssignmentOnAgentsAPI.AssignTests`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**agentId** | **string** | Unique ID for the Enterprise Agent cluster to add new agents to. | 

### Other Parameters

Other parameters are passed through a pointer to a ApiAssignTestsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **agentTestsAssignRequest** | [**AgentTestsAssignRequest**](AgentTestsAssignRequest.md) |  | 
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**AgentDetails**](AgentDetails.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## OverwriteTests

> AgentDetails OverwriteTests(agentId).AgentTestsAssignRequest(agentTestsAssignRequest).Aid(aid).Execute()

Overwrite tests assigned to an agent

Replaces all tests assigned to a specific agent with the new set of test IDs provided.

**Required permissions**

For access requirements that apply to all API operations, see [API access and permissions](https://developer.cisco.com/docs/thousandeyes/v7/authentication/#api-access-and-permissions).

This operation requires the *Edit tests* permission (`SETTINGS_TESTS_UPDATE`).

**Important notes:**

  * The operation fails if the specified agent does not exist.

  * If any test ID is invalid, the operation is canceled and no changes are made.

  * Already assigned tests that are also in the request are ignored.

  * Previously assigned tests not included in the request will be removed.


### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/agents"
)

func main() {
	agentId := "281474976710706" // string | Unique ID for the Enterprise Agent cluster to add new agents to.
	agentTestsAssignRequest := *agents.NewAgentTestsAssignRequest() // AgentTestsAssignRequest | 
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*agents.TestsAssignmentOnAgentsAPIService)(&apiClient.Common)

	resp, r, err := api.OverwriteTests(agentId).AgentTestsAssignRequest(agentTestsAssignRequest).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TestsAssignmentOnAgentsAPI.OverwriteTests`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `OverwriteTests`: AgentDetails
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `TestsAssignmentOnAgentsAPI.OverwriteTests`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**agentId** | **string** | Unique ID for the Enterprise Agent cluster to add new agents to. | 

### Other Parameters

Other parameters are passed through a pointer to a ApiOverwriteTestsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **agentTestsAssignRequest** | [**AgentTestsAssignRequest**](AgentTestsAssignRequest.md) |  | 
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**AgentDetails**](AgentDetails.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## UnassignTests

> AgentDetails UnassignTests(agentId).AgentTestsAssignRequest(agentTestsAssignRequest).Aid(aid).Execute()

Unassign tests from an agent

Unassigns the specified tests from a specific agent.

**Required permissions**

For access requirements that apply to all API operations, see [API access and permissions](https://developer.cisco.com/docs/thousandeyes/v7/authentication/#api-access-and-permissions).

This operation requires the *Edit tests* permission (`SETTINGS_TESTS_UPDATE`).

**Important notes:**

  * The operation fails if the specified agent does not exist.

  * If any test ID is invalid, the operation is canceled and no changes are made.


### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/agents"
)

func main() {
	agentId := "281474976710706" // string | Unique ID for the Enterprise Agent cluster to add new agents to.
	agentTestsAssignRequest := *agents.NewAgentTestsAssignRequest() // AgentTestsAssignRequest | 
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*agents.TestsAssignmentOnAgentsAPIService)(&apiClient.Common)

	resp, r, err := api.UnassignTests(agentId).AgentTestsAssignRequest(agentTestsAssignRequest).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TestsAssignmentOnAgentsAPI.UnassignTests`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `UnassignTests`: AgentDetails
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `TestsAssignmentOnAgentsAPI.UnassignTests`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**agentId** | **string** | Unique ID for the Enterprise Agent cluster to add new agents to. | 

### Other Parameters

Other parameters are passed through a pointer to a ApiUnassignTestsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **agentTestsAssignRequest** | [**AgentTestsAssignRequest**](AgentTestsAssignRequest.md) |  | 
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**AgentDetails**](AgentDetails.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)

