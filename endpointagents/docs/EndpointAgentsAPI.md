# EndpointAgentsAPI

All URIs are relative to *https://api.thousandeyes.com/v7*

Method | HTTP request | Description
------------- | ------------- | -------------
[**BulkRestoreEndpointAgents**](EndpointAgentsAPI.md#BulkRestoreEndpointAgents) | **Post** /endpoint/agents/restore/bulk | Bulk restore endpoint agents
[**DeleteEndpointAgent**](EndpointAgentsAPI.md#DeleteEndpointAgent) | **Delete** /endpoint/agents/{agentId} | Delete endpoint agent
[**DisableEndpointAgent**](EndpointAgentsAPI.md#DisableEndpointAgent) | **Post** /endpoint/agents/{agentId}/disable | Disable endpoint agent
[**EnableEndpointAgent**](EndpointAgentsAPI.md#EnableEndpointAgent) | **Post** /endpoint/agents/{agentId}/enable | Enable endpoint agent
[**FilterEndpointAgents**](EndpointAgentsAPI.md#FilterEndpointAgents) | **Post** /endpoint/agents/filter | Filter endpoint agents
[**GetEndpointAgent**](EndpointAgentsAPI.md#GetEndpointAgent) | **Get** /endpoint/agents/{agentId} | Retrieve endpoint agent
[**GetEndpointAgents**](EndpointAgentsAPI.md#GetEndpointAgents) | **Get** /endpoint/agents | List endpoint agents
[**GetEndpointAgentsConnectionString**](EndpointAgentsAPI.md#GetEndpointAgentsConnectionString) | **Get** /endpoint/agents/connection-string | Get agent connection string
[**UpdateEndpointAgent**](EndpointAgentsAPI.md#UpdateEndpointAgent) | **Patch** /endpoint/agents/{agentId} | Update endpoint agent



## BulkRestoreEndpointAgents

> EndpointAgentBulkRestoreResponse BulkRestoreEndpointAgents().EndpointAgentBulkRestoreRequest(endpointAgentBulkRestoreRequest).Aid(aid).Execute()

Bulk restore endpoint agents

Restores recoverable Endpoint Agents in the specified account group that were deleted up to one year ago. Provide the IDs of the agents to restore in the `agentIds` request property.

**Required permissions**

For access requirements that apply to all API operations, see [API access and permissions](https://developer.cisco.com/docs/thousandeyes/v7/authentication/#api-access-and-permissions).

This operation requires the *Edit endpoint agent settings* permission (`SETTINGS_ENDPOINT_AGENTS_UPDATE`).

If the required permission is missing, the API returns a request-level `403 Forbidden` and no agents are processed.

Submit 1 to 1,000 nonblank agent IDs per request. Duplicate IDs are processed once, and results are returned in the order of each ID's first occurrence. Repeat the request with additional agent IDs to restore more than 1,000 agents. Use `deletedOnly=true` when listing agents to find recoverable deleted agents.

Each agent receives an independent result. Unknown agent IDs and IDs outside the selected account group return `404`. Already-active agents return `200` without a state change.

Restored agents retain their license type and enabled or disabled state. Previous labels, test assignments, and wireless sensor configurations are not restored. If restoring the eligible agents would exceed the available license or account capacity, none of those agents are restored and each returns an item status of `403` within a `207 Multi-Status` response. Results for unknown, unrecoverable, or already-active agents are still returned.

A `202` item status means the API accepted the restore request. Restoration may still be pending.
To check the agent's current state, follow the item's `agent` link.
This follow-up request requires the permissions listed in [Retrieve endpoint agent](https://developer.cisco.com/docs/thousandeyes/v7/retrieve-endpoint-agent/).

Requests that pass request-level validation and authorization return `207 Multi-Status`, even if every item fails. Malformed requests return `400 Bad Request`. An unexpected server or transport failure can occur after some restore requests have been accepted. Retrying an already-active agent is a successful no-op.


### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/endpointagents"
)

func main() {
	endpointAgentBulkRestoreRequest := *endpointagents.NewEndpointAgentBulkRestoreRequest([]string{"AgentIds_example"}) // EndpointAgentBulkRestoreRequest | Agent IDs to restore.
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*endpointagents.EndpointAgentsAPIService)(&apiClient.Common)

	resp, r, err := api.BulkRestoreEndpointAgents().EndpointAgentBulkRestoreRequest(endpointAgentBulkRestoreRequest).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EndpointAgentsAPI.BulkRestoreEndpointAgents`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `BulkRestoreEndpointAgents`: EndpointAgentBulkRestoreResponse
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `EndpointAgentsAPI.BulkRestoreEndpointAgents`: %v\n", string(respJSON))
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a ApiBulkRestoreEndpointAgentsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **endpointAgentBulkRestoreRequest** | [**EndpointAgentBulkRestoreRequest**](EndpointAgentBulkRestoreRequest.md) | Agent IDs to restore. | 
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**EndpointAgentBulkRestoreResponse**](EndpointAgentBulkRestoreResponse.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## DeleteEndpointAgent

> DeleteEndpointAgent(agentId).Aid(aid).Expand(expand).Execute()

Delete endpoint agent

Deletes the agent with the specified `agent_id`.


### Example

```go
package main

import (
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/endpointagents"
)

func main() {
	agentId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | The identifier of the agent to operate on.
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)
	expand := []endpointagents.ExpandEndpointAgentOptions{endpointagents.ExpandEndpointAgentOptions("clients")} // []ExpandEndpointAgentOptions | This optional parameter allows you to control the expansion of test resources associated with the agent. By default, no expansion occurs when this query parameter is omitted. To expand the \"clients\" resource, include the query parameter `?expand=clients`.  For multiple expansions, you have two options:    * Separate the values with commas. For example, `?expandAgent=clients,tasks`. * Specify the parameter multiple times. For example, `?expandAgent=clients&expandAgent=tasks`.  This parameter offers flexibility for users to customize the expansion of specific resources related to the agent.  (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*endpointagents.EndpointAgentsAPIService)(&apiClient.Common)

	r, err := api.DeleteEndpointAgent(agentId).Aid(aid).Expand(expand).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EndpointAgentsAPI.DeleteEndpointAgent`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**agentId** | **string** | The identifier of the agent to operate on. | 

### Other Parameters

Other parameters are passed through a pointer to a ApiDeleteEndpointAgentRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 
 **expand** | [**[]ExpandEndpointAgentOptions**](ExpandEndpointAgentOptions.md) | This optional parameter allows you to control the expansion of test resources associated with the agent. By default, no expansion occurs when this query parameter is omitted. To expand the \&quot;clients\&quot; resource, include the query parameter &#x60;?expand&#x3D;clients&#x60;.  For multiple expansions, you have two options:    * Separate the values with commas. For example, &#x60;?expandAgent&#x3D;clients,tasks&#x60;. * Specify the parameter multiple times. For example, &#x60;?expandAgent&#x3D;clients&amp;expandAgent&#x3D;tasks&#x60;.  This parameter offers flexibility for users to customize the expansion of specific resources related to the agent.  | 

### Return type

 (empty response body)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## DisableEndpointAgent

> EndpointAgent DisableEndpointAgent(agentId).Aid(aid).Execute()

Disable endpoint agent

Disables an endpoint agent. If the agent is already disabled, this operation has no effect.

**Required permissions**

This operation requires all of the following permissions:

* View endpoint agent settings (`SETTINGS_ENDPOINT_AGENTS_READ`)
* Edit endpoint agent settings (`SETTINGS_ENDPOINT_AGENTS_UPDATE`)
* View endpoint experience data that identifies network (`VIEWS_ENDPOINT_AGENTS_PII_NETWORK_DATA`)
* View endpoint experience data that identifies users (`VIEWS_ENDPOINT_AGENTS_PII_USER_DATA`)
* View endpoint experience data that identifies Endpoint Agents (`VIEWS_ENDPOINT_AGENTS_PII_AGENT_DATA`)
* View endpoint experience data that identifies location (`VIEWS_ENDPOINT_AGENTS_PII_LOCATION_DATA`)

If any required permission is missing, the API returns `403 Forbidden`.


### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/endpointagents"
)

func main() {
	agentId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | The identifier of the agent to operate on.
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*endpointagents.EndpointAgentsAPIService)(&apiClient.Common)

	resp, r, err := api.DisableEndpointAgent(agentId).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EndpointAgentsAPI.DisableEndpointAgent`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `DisableEndpointAgent`: EndpointAgent
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `EndpointAgentsAPI.DisableEndpointAgent`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**agentId** | **string** | The identifier of the agent to operate on. | 

### Other Parameters

Other parameters are passed through a pointer to a ApiDisableEndpointAgentRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**EndpointAgent**](EndpointAgent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## EnableEndpointAgent

> EndpointAgent EnableEndpointAgent(agentId).Aid(aid).Execute()

Enable endpoint agent

Enables an endpoint agent. If the agent is already enabled, this operation has no effect.

**Required permissions**

This operation requires all of the following permissions:

* View endpoint agent settings (`SETTINGS_ENDPOINT_AGENTS_READ`)
* Edit endpoint agent settings (`SETTINGS_ENDPOINT_AGENTS_UPDATE`)
* View endpoint experience data that identifies network (`VIEWS_ENDPOINT_AGENTS_PII_NETWORK_DATA`)
* View endpoint experience data that identifies users (`VIEWS_ENDPOINT_AGENTS_PII_USER_DATA`)
* View endpoint experience data that identifies Endpoint Agents (`VIEWS_ENDPOINT_AGENTS_PII_AGENT_DATA`)
* View endpoint experience data that identifies location (`VIEWS_ENDPOINT_AGENTS_PII_LOCATION_DATA`)

If any required permission is missing, the API returns `403 Forbidden`.


### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/endpointagents"
)

func main() {
	agentId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | The identifier of the agent to operate on.
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*endpointagents.EndpointAgentsAPIService)(&apiClient.Common)

	resp, r, err := api.EnableEndpointAgent(agentId).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EndpointAgentsAPI.EnableEndpointAgent`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `EnableEndpointAgent`: EndpointAgent
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `EndpointAgentsAPI.EnableEndpointAgent`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**agentId** | **string** | The identifier of the agent to operate on. | 

### Other Parameters

Other parameters are passed through a pointer to a ApiEnableEndpointAgentRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**EndpointAgent**](EndpointAgent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## FilterEndpointAgents

> FilterEndpointAgentsResponse FilterEndpointAgents().AgentSearchRequest(agentSearchRequest).Max(max).Cursor(cursor).Aid(aid).Expand(expand).IncludeDeleted(includeDeleted).Execute()

Filter endpoint agents

Retrieves a list of endpoint agents within the specified account group that match the specified filters.

**Required permissions**

This operation requires all of the following permissions:

* View endpoint agent settings (`SETTINGS_ENDPOINT_AGENTS_READ`)
* View endpoint experience data that identifies network (`VIEWS_ENDPOINT_AGENTS_PII_NETWORK_DATA`)
* View endpoint experience data that identifies users (`VIEWS_ENDPOINT_AGENTS_PII_USER_DATA`)
* View endpoint experience data that identifies Endpoint Agents (`VIEWS_ENDPOINT_AGENTS_PII_AGENT_DATA`)
* View endpoint experience data that identifies location (`VIEWS_ENDPOINT_AGENTS_PII_LOCATION_DATA`)

If any required permission is missing, the API returns `403 Forbidden`.

If no agents match the filter criteria, the API returns an empty array.


### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/endpointagents"
)

func main() {
	agentSearchRequest := *endpointagents.NewAgentSearchRequest() // AgentSearchRequest | The filter options for advanced search filtering for agents.
	max := int32(5) // int32 | (Optional) Maximum number of objects to return. (optional)
	cursor := "cursor_example" // string | (Optional) Opaque cursor used for pagination. Clients should use `next` value from `_links` instead of this parameter. (optional)
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)
	expand := []endpointagents.ExpandEndpointAgentOptions{endpointagents.ExpandEndpointAgentOptions("clients")} // []ExpandEndpointAgentOptions | This optional parameter allows you to control the expansion of test resources associated with the agent. By default, no expansion occurs when this query parameter is omitted. To expand the \"clients\" resource, include the query parameter `?expand=clients`.  For multiple expansions, you have two options:    * Separate the values with commas. For example, `?expandAgent=clients,tasks`. * Specify the parameter multiple times. For example, `?expandAgent=clients&expandAgent=tasks`.  This parameter offers flexibility for users to customize the expansion of specific resources related to the agent.  (optional)
	includeDeleted := false // bool | When requesting entities, set to `true` if you want to see deleted entities. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*endpointagents.EndpointAgentsAPIService)(&apiClient.Common)

	resp, r, err := api.FilterEndpointAgents().AgentSearchRequest(agentSearchRequest).Max(max).Cursor(cursor).Aid(aid).Expand(expand).IncludeDeleted(includeDeleted).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EndpointAgentsAPI.FilterEndpointAgents`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `FilterEndpointAgents`: FilterEndpointAgentsResponse
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `EndpointAgentsAPI.FilterEndpointAgents`: %v\n", string(respJSON))
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a ApiFilterEndpointAgentsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **agentSearchRequest** | [**AgentSearchRequest**](AgentSearchRequest.md) | The filter options for advanced search filtering for agents. | 
 **max** | **int32** | (Optional) Maximum number of objects to return. | 
 **cursor** | **string** | (Optional) Opaque cursor used for pagination. Clients should use &#x60;next&#x60; value from &#x60;_links&#x60; instead of this parameter. | 
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 
 **expand** | [**[]ExpandEndpointAgentOptions**](ExpandEndpointAgentOptions.md) | This optional parameter allows you to control the expansion of test resources associated with the agent. By default, no expansion occurs when this query parameter is omitted. To expand the \&quot;clients\&quot; resource, include the query parameter &#x60;?expand&#x3D;clients&#x60;.  For multiple expansions, you have two options:    * Separate the values with commas. For example, &#x60;?expandAgent&#x3D;clients,tasks&#x60;. * Specify the parameter multiple times. For example, &#x60;?expandAgent&#x3D;clients&amp;expandAgent&#x3D;tasks&#x60;.  This parameter offers flexibility for users to customize the expansion of specific resources related to the agent.  | 
 **includeDeleted** | **bool** | When requesting entities, set to &#x60;true&#x60; if you want to see deleted entities. | 

### Return type

[**FilterEndpointAgentsResponse**](FilterEndpointAgentsResponse.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## GetEndpointAgent

> EndpointAgent GetEndpointAgent(agentId).Aid(aid).Expand(expand).IncludeDeleted(includeDeleted).Execute()

Retrieve endpoint agent

Retrieves details of an agent with the specified `agent_id`.

**Required permissions**

This operation requires all of the following permissions:

* View endpoint agent settings (`SETTINGS_ENDPOINT_AGENTS_READ`)
* View endpoint experience data that identifies network (`VIEWS_ENDPOINT_AGENTS_PII_NETWORK_DATA`)
* View endpoint experience data that identifies users (`VIEWS_ENDPOINT_AGENTS_PII_USER_DATA`)
* View endpoint experience data that identifies Endpoint Agents (`VIEWS_ENDPOINT_AGENTS_PII_AGENT_DATA`)
* View endpoint experience data that identifies location (`VIEWS_ENDPOINT_AGENTS_PII_LOCATION_DATA`)

If any required permission is missing, the API returns `403 Forbidden`.


### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/endpointagents"
)

func main() {
	agentId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | The identifier of the agent to operate on.
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)
	expand := []endpointagents.ExpandEndpointAgentOptions{endpointagents.ExpandEndpointAgentOptions("clients")} // []ExpandEndpointAgentOptions | This optional parameter allows you to control the expansion of test resources associated with the agent. By default, no expansion occurs when this query parameter is omitted. To expand the \"clients\" resource, include the query parameter `?expand=clients`.  For multiple expansions, you have two options:    * Separate the values with commas. For example, `?expandAgent=clients,tasks`. * Specify the parameter multiple times. For example, `?expandAgent=clients&expandAgent=tasks`.  This parameter offers flexibility for users to customize the expansion of specific resources related to the agent.  (optional)
	includeDeleted := false // bool | When requesting entities, set to `true` if you want to see deleted entities. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*endpointagents.EndpointAgentsAPIService)(&apiClient.Common)

	resp, r, err := api.GetEndpointAgent(agentId).Aid(aid).Expand(expand).IncludeDeleted(includeDeleted).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EndpointAgentsAPI.GetEndpointAgent`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `GetEndpointAgent`: EndpointAgent
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `EndpointAgentsAPI.GetEndpointAgent`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**agentId** | **string** | The identifier of the agent to operate on. | 

### Other Parameters

Other parameters are passed through a pointer to a ApiGetEndpointAgentRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 
 **expand** | [**[]ExpandEndpointAgentOptions**](ExpandEndpointAgentOptions.md) | This optional parameter allows you to control the expansion of test resources associated with the agent. By default, no expansion occurs when this query parameter is omitted. To expand the \&quot;clients\&quot; resource, include the query parameter &#x60;?expand&#x3D;clients&#x60;.  For multiple expansions, you have two options:    * Separate the values with commas. For example, &#x60;?expandAgent&#x3D;clients,tasks&#x60;. * Specify the parameter multiple times. For example, &#x60;?expandAgent&#x3D;clients&amp;expandAgent&#x3D;tasks&#x60;.  This parameter offers flexibility for users to customize the expansion of specific resources related to the agent.  | 
 **includeDeleted** | **bool** | When requesting entities, set to &#x60;true&#x60; if you want to see deleted entities. | 

### Return type

[**EndpointAgent**](EndpointAgent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## GetEndpointAgents

> ListEndpointAgentsResponse GetEndpointAgents().Max(max).Cursor(cursor).Aid(aid).Expand(expand).IncludeDeleted(includeDeleted).DeletedOnly(deletedOnly).UseAllPermittedAids(useAllPermittedAids).AgentName(agentName).ComputerName(computerName).Execute()

List endpoint agents

Retrieves a list of endpoint agents in a given account group.

Set `includeDeleted=true` to include recoverable deleted agents alongside active agents,
or set `deletedOnly=true` to list only recoverable deleted agents.
Both options return deleted agents only if they were deleted up to one year ago.
Use the `id` values returned for deleted agents as `agentIds` in a bulk restore request.

**Required permissions**

This operation requires all of the following permissions:

* View endpoint agent settings (`SETTINGS_ENDPOINT_AGENTS_READ`)
* View endpoint experience data that identifies network (`VIEWS_ENDPOINT_AGENTS_PII_NETWORK_DATA`)
* View endpoint experience data that identifies users (`VIEWS_ENDPOINT_AGENTS_PII_USER_DATA`)
* View endpoint experience data that identifies Endpoint Agents (`VIEWS_ENDPOINT_AGENTS_PII_AGENT_DATA`)
* View endpoint experience data that identifies location (`VIEWS_ENDPOINT_AGENTS_PII_LOCATION_DATA`)

If any required permission is missing, the API returns `403 Forbidden`.

If there are no agents in the specified account group, the API returns an empty array.


### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/endpointagents"
)

func main() {
	max := int32(5) // int32 | (Optional) Maximum number of objects to return. (optional)
	cursor := "cursor_example" // string | (Optional) Opaque cursor used for pagination. Clients should use `next` value from `_links` instead of this parameter. (optional)
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)
	expand := []endpointagents.ExpandEndpointAgentOptions{endpointagents.ExpandEndpointAgentOptions("clients")} // []ExpandEndpointAgentOptions | This optional parameter allows you to control the expansion of test resources associated with the agent. By default, no expansion occurs when this query parameter is omitted. To expand the \"clients\" resource, include the query parameter `?expand=clients`.  For multiple expansions, you have two options:    * Separate the values with commas. For example, `?expandAgent=clients,tasks`. * Specify the parameter multiple times. For example, `?expandAgent=clients&expandAgent=tasks`.  This parameter offers flexibility for users to customize the expansion of specific resources related to the agent.  (optional)
	includeDeleted := false // bool | When requesting entities, set to `true` if you want to see deleted entities. (optional)
	deletedOnly := true // bool | When `true`, returns only recoverable agents deleted up to one year ago. This takes precedence over `includeDeleted`.  (optional) (default to false)
	useAllPermittedAids := false // bool | Set to `true` to load data from all accounts the user has access to. (optional) (default to false)
	agentName := "agentName_example" // string | Returns only agents with the specified name.  This is an exact match only.  (optional)
	computerName := "computerName_example" // string | Returns only agents with the specified computer name. This is an exact match only.  (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*endpointagents.EndpointAgentsAPIService)(&apiClient.Common)

	resp, r, err := api.GetEndpointAgents().Max(max).Cursor(cursor).Aid(aid).Expand(expand).IncludeDeleted(includeDeleted).DeletedOnly(deletedOnly).UseAllPermittedAids(useAllPermittedAids).AgentName(agentName).ComputerName(computerName).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EndpointAgentsAPI.GetEndpointAgents`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `GetEndpointAgents`: ListEndpointAgentsResponse
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `EndpointAgentsAPI.GetEndpointAgents`: %v\n", string(respJSON))
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a ApiGetEndpointAgentsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **max** | **int32** | (Optional) Maximum number of objects to return. | 
 **cursor** | **string** | (Optional) Opaque cursor used for pagination. Clients should use &#x60;next&#x60; value from &#x60;_links&#x60; instead of this parameter. | 
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 
 **expand** | [**[]ExpandEndpointAgentOptions**](ExpandEndpointAgentOptions.md) | This optional parameter allows you to control the expansion of test resources associated with the agent. By default, no expansion occurs when this query parameter is omitted. To expand the \&quot;clients\&quot; resource, include the query parameter &#x60;?expand&#x3D;clients&#x60;.  For multiple expansions, you have two options:    * Separate the values with commas. For example, &#x60;?expandAgent&#x3D;clients,tasks&#x60;. * Specify the parameter multiple times. For example, &#x60;?expandAgent&#x3D;clients&amp;expandAgent&#x3D;tasks&#x60;.  This parameter offers flexibility for users to customize the expansion of specific resources related to the agent.  | 
 **includeDeleted** | **bool** | When requesting entities, set to &#x60;true&#x60; if you want to see deleted entities. | 
 **deletedOnly** | **bool** | When &#x60;true&#x60;, returns only recoverable agents deleted up to one year ago. This takes precedence over &#x60;includeDeleted&#x60;.  | [default to false]
 **useAllPermittedAids** | **bool** | Set to &#x60;true&#x60; to load data from all accounts the user has access to. | [default to false]
 **agentName** | **string** | Returns only agents with the specified name.  This is an exact match only.  | 
 **computerName** | **string** | Returns only agents with the specified computer name. This is an exact match only.  | 

### Return type

[**ListEndpointAgentsResponse**](ListEndpointAgentsResponse.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## GetEndpointAgentsConnectionString

> ConnectionString GetEndpointAgentsConnectionString().Aid(aid).Execute()

Get agent connection string

### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/endpointagents"
)

func main() {
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*endpointagents.EndpointAgentsAPIService)(&apiClient.Common)

	resp, r, err := api.GetEndpointAgentsConnectionString().Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EndpointAgentsAPI.GetEndpointAgentsConnectionString`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `GetEndpointAgentsConnectionString`: ConnectionString
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `EndpointAgentsAPI.GetEndpointAgentsConnectionString`: %v\n", string(respJSON))
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a ApiGetEndpointAgentsConnectionStringRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**ConnectionString**](ConnectionString.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## UpdateEndpointAgent

> EndpointAgent UpdateEndpointAgent(agentId).Aid(aid).Expand(expand).EndpointAgentUpdate(endpointAgentUpdate).Execute()

Update endpoint agent

Updates the agent with the specified `agent_id`. This API supports the modification of the following fields:

* `name`

* `licenseType`

**Required permissions**

This operation requires all of the following permissions:

* View endpoint agent settings (`SETTINGS_ENDPOINT_AGENTS_READ`)
* Edit endpoint agent settings (`SETTINGS_ENDPOINT_AGENTS_UPDATE`)
* View endpoint experience data that identifies network (`VIEWS_ENDPOINT_AGENTS_PII_NETWORK_DATA`)
* View endpoint experience data that identifies users (`VIEWS_ENDPOINT_AGENTS_PII_USER_DATA`)
* View endpoint experience data that identifies Endpoint Agents (`VIEWS_ENDPOINT_AGENTS_PII_AGENT_DATA`)
* View endpoint experience data that identifies location (`VIEWS_ENDPOINT_AGENTS_PII_LOCATION_DATA`)

If any required permission is missing, the API returns `403 Forbidden`.

Any attempt to update fields other than those listed above, with a value different from their current value, results in a `400 Bad Request` response.


### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/endpointagents"
)

func main() {
	agentId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | The identifier of the agent to operate on.
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)
	expand := []endpointagents.ExpandEndpointAgentOptions{endpointagents.ExpandEndpointAgentOptions("clients")} // []ExpandEndpointAgentOptions | This optional parameter allows you to control the expansion of test resources associated with the agent. By default, no expansion occurs when this query parameter is omitted. To expand the \"clients\" resource, include the query parameter `?expand=clients`.  For multiple expansions, you have two options:    * Separate the values with commas. For example, `?expandAgent=clients,tasks`. * Specify the parameter multiple times. For example, `?expandAgent=clients&expandAgent=tasks`.  This parameter offers flexibility for users to customize the expansion of specific resources related to the agent.  (optional)
	endpointAgentUpdate := *endpointagents.NewEndpointAgentUpdate() // EndpointAgentUpdate | Fields to modify on the agent (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*endpointagents.EndpointAgentsAPIService)(&apiClient.Common)

	resp, r, err := api.UpdateEndpointAgent(agentId).Aid(aid).Expand(expand).EndpointAgentUpdate(endpointAgentUpdate).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EndpointAgentsAPI.UpdateEndpointAgent`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `UpdateEndpointAgent`: EndpointAgent
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `EndpointAgentsAPI.UpdateEndpointAgent`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**agentId** | **string** | The identifier of the agent to operate on. | 

### Other Parameters

Other parameters are passed through a pointer to a ApiUpdateEndpointAgentRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 
 **expand** | [**[]ExpandEndpointAgentOptions**](ExpandEndpointAgentOptions.md) | This optional parameter allows you to control the expansion of test resources associated with the agent. By default, no expansion occurs when this query parameter is omitted. To expand the \&quot;clients\&quot; resource, include the query parameter &#x60;?expand&#x3D;clients&#x60;.  For multiple expansions, you have two options:    * Separate the values with commas. For example, &#x60;?expandAgent&#x3D;clients,tasks&#x60;. * Specify the parameter multiple times. For example, &#x60;?expandAgent&#x3D;clients&amp;expandAgent&#x3D;tasks&#x60;.  This parameter offers flexibility for users to customize the expansion of specific resources related to the agent.  | 
 **endpointAgentUpdate** | [**EndpointAgentUpdate**](EndpointAgentUpdate.md) | Fields to modify on the agent | 

### Return type

[**EndpointAgent**](EndpointAgent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)

