# CloudAndEnterpriseAgentsAPI

All URIs are relative to *https://api.thousandeyes.com/v7*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DeleteAgent**](CloudAndEnterpriseAgentsAPI.md#DeleteAgent) | **Delete** /agents/{agentId} | Delete Enterprise Agent
[**GetAgent**](CloudAndEnterpriseAgentsAPI.md#GetAgent) | **Get** /agents/{agentId} | Retrieve Cloud and Enterprise Agent
[**GetAgents**](CloudAndEnterpriseAgentsAPI.md#GetAgents) | **Get** /agents | List Cloud and Enterprise Agents
[**UpdateAgent**](CloudAndEnterpriseAgentsAPI.md#UpdateAgent) | **Put** /agents/{agentId} | Update Enterprise Agent



## DeleteAgent

> DeleteAgent(agentId).Aid(aid).Execute()

Delete Enterprise Agent

Deletes an Enterprise Agent.

**Required permissions**

For access requirements that apply to all API operations, see [API access and permissions](https://developer.cisco.com/docs/thousandeyes/v7/authentication/#api-access-and-permissions).

This operation requires the *Edit agents in account group* permission (`SETTINGS_AGENTS_UPDATE`).

Important notes related to agent removal:

* If an agent is deleted, the modification date for tests using that agent at the time it was deleted will be changed.

* If a deleted agent is the final remaining agent on a test, then the test will be disabled when the agent is removed.

* If an agent is removed, it must be re-initialized to use the same machine again in different context. Virtual Appliances can be updated using the Reset State button in the Advanced tab of the agent management interface. Users running packaged versions of Linux will need to remove /var/lib/te-agent/\*.sqlite in order to reinitialize an agent.


### Example

```go
package main

import (
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/agents"
)

func main() {
	agentId := "281474976710706" // string | Unique ID for the agent.
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*agents.CloudAndEnterpriseAgentsAPIService)(&apiClient.Common)

	r, err := api.DeleteAgent(agentId).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudAndEnterpriseAgentsAPI.DeleteAgent`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**agentId** | **string** | Unique ID for the agent. | 

### Other Parameters

Other parameters are passed through a pointer to a ApiDeleteAgentRequest struct via the builder pattern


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


## GetAgent

> AgentDetails GetAgent(agentId).Aid(aid).Expand(expand).Execute()

Retrieve Cloud and Enterprise Agent

Returns details for an agent, including assigned tests.

**Required permissions**

For access requirements that apply to all API operations, see [API access and permissions](https://developer.cisco.com/docs/thousandeyes/v7/authentication/#api-access-and-permissions).

This operation requires the *View agents in account group* permission (`SETTINGS_AGENTS_READ`).

For Enterprise Agents, this operation returns additional details, including utilization data, assigned accounts, a list of account groups the agent is assigned to, and utilization details.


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
	agentId := "281474976710706" // string | Unique ID for the agent.
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)
	expand := []agents.AgentDetailsExpand{agents.AgentDetailsExpand("cluster-member")} // []AgentDetailsExpand | Optional parameter, off by default. Indicates which agent sub-resource to expand. For example, if you wish to expand the `clusterMembers` sub-resource, pass the `?expand=cluster-member` query. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*agents.CloudAndEnterpriseAgentsAPIService)(&apiClient.Common)

	resp, r, err := api.GetAgent(agentId).Aid(aid).Expand(expand).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudAndEnterpriseAgentsAPI.GetAgent`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `GetAgent`: AgentDetails
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `CloudAndEnterpriseAgentsAPI.GetAgent`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**agentId** | **string** | Unique ID for the agent. | 

### Other Parameters

Other parameters are passed through a pointer to a ApiGetAgentRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 
 **expand** | [**[]AgentDetailsExpand**](AgentDetailsExpand.md) | Optional parameter, off by default. Indicates which agent sub-resource to expand. For example, if you wish to expand the &#x60;clusterMembers&#x60; sub-resource, pass the &#x60;?expand&#x3D;cluster-member&#x60; query. | 

### Return type

[**AgentDetails**](AgentDetails.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## GetAgents

> CloudEnterpriseAgents GetAgents().Aid(aid).Expand(expand).AgentTypes(agentTypes).Labels(labels).TagKeys(tagKeys).Execute()

List Cloud and Enterprise Agents

List the Cloud and Enterprise Agents available to your account in ThousandEyes.

**Required permissions**

For access requirements that apply to all API operations, see [API access and permissions](https://developer.cisco.com/docs/thousandeyes/v7/authentication/#api-access-and-permissions).

This operation requires the *View agents in account group* permission (`SETTINGS_AGENTS_READ`).

If an agent is an Enterprise Agent, this operation returns the agent’s public and private IP addresses, as well as the public network where the agent is located.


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
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)
	expand := []agents.AgentListExpand{agents.AgentListExpand("cluster-member")} // []AgentListExpand | Optional parameter, off by default. Indicates which agent sub-resource to expand. For example, if you wish to expand the `clusterMembers` sub-resource, pass the `?expand=cluster-member` query. (optional)
	agentTypes := []agents.CloudEnterpriseAgentType{agents.CloudEnterpriseAgentType("cloud")} // []CloudEnterpriseAgentType | Specifies the type of agent to request. (optional)
	labels := []string{"myCustomLabeledAgent"} // []string | Specifies the labels of the agents to request. (optional)
	tagKeys := []string{"myCustomTagKeyForAgent"} // []string | Specifies which tag keys to request from the agents. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*agents.CloudAndEnterpriseAgentsAPIService)(&apiClient.Common)

	resp, r, err := api.GetAgents().Aid(aid).Expand(expand).AgentTypes(agentTypes).Labels(labels).TagKeys(tagKeys).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudAndEnterpriseAgentsAPI.GetAgents`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `GetAgents`: CloudEnterpriseAgents
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `CloudAndEnterpriseAgentsAPI.GetAgents`: %v\n", string(respJSON))
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a ApiGetAgentsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 
 **expand** | [**[]AgentListExpand**](AgentListExpand.md) | Optional parameter, off by default. Indicates which agent sub-resource to expand. For example, if you wish to expand the &#x60;clusterMembers&#x60; sub-resource, pass the &#x60;?expand&#x3D;cluster-member&#x60; query. | 
 **agentTypes** | [**[]CloudEnterpriseAgentType**](CloudEnterpriseAgentType.md) | Specifies the type of agent to request. | 
 **labels** | **[]string** | Specifies the labels of the agents to request. | 
 **tagKeys** | **[]string** | Specifies which tag keys to request from the agents. | 

### Return type

[**CloudEnterpriseAgents**](CloudEnterpriseAgents.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)


## UpdateAgent

> AgentDetails UpdateAgent(agentId).AgentRequest(agentRequest).Aid(aid).Expand(expand).Execute()

Update Enterprise Agent

Updates details for an Enterprise Agent. This operation can only be used for Enterprise Agents.

**Required permissions**

For access requirements that apply to all API operations, see [API access and permissions](https://developer.cisco.com/docs/thousandeyes/v7/authentication/#api-access-and-permissions).

This operation requires the *Edit agents in account group* permission (`SETTINGS_AGENTS_UPDATE`).

Important notes related to agent modification on tests:

* if an agent is removed from a test, the modification date for tests using that agent at the time it was removed will be changed.

* If an agent is removed from an entire account group, then all tests using this agent in the removed account group will be updated to reflect the removed agent.

* If a removed agent is the final remaining agent on a test, then the test will be disabled when the agent is removed.


Users can update the following fields:

* `agentName`: String representation of an agent. No two agents can have the same display name.

* `enabled`: Boolean representation of agent state.

* `accountGroups`: An array of account group ids. See `v7/account-groups` to pull a list of account IDs.

* `tests`: An array of test Is. See `v7/tests` to retrieve a list tests available in the current account context.

* `ipv6Policy`: Enum representation of the IP version policy.

* `keepBrowserCache`: Boolean representation of the Keep browser cache state.

* `targetForTests`: String representation of the target IP address or domain name. This represents the test destination when agent is acting as a test target in an agent-to-agent test.

* `localResolutionPrefixes`: This array of strings represents the public IP ranges where the Enterprise Agent performs rDNS (Reverse DNS) lookups. The range should be in CIDR notation, such as `10.1.1.0/24`. Please note that a maximum of 5 prefixes is allowed. This only applies to Enterprise Agents and Enterprise Agent clusters.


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
	agentId := "281474976710706" // string | Unique ID for the agent.
	agentRequest := *agents.NewAgentRequest() // AgentRequest | 
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)
	expand := []agents.AgentDetailsExpand{agents.AgentDetailsExpand("cluster-member")} // []AgentDetailsExpand | Optional parameter, off by default. Indicates which agent sub-resource to expand. For example, if you wish to expand the `clusterMembers` sub-resource, pass the `?expand=cluster-member` query. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*agents.CloudAndEnterpriseAgentsAPIService)(&apiClient.Common)

	resp, r, err := api.UpdateAgent(agentId).AgentRequest(agentRequest).Aid(aid).Expand(expand).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudAndEnterpriseAgentsAPI.UpdateAgent`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `UpdateAgent`: AgentDetails
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `CloudAndEnterpriseAgentsAPI.UpdateAgent`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**agentId** | **string** | Unique ID for the agent. | 

### Other Parameters

Other parameters are passed through a pointer to a ApiUpdateAgentRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **agentRequest** | [**AgentRequest**](AgentRequest.md) |  | 
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 
 **expand** | [**[]AgentDetailsExpand**](AgentDetailsExpand.md) | Optional parameter, off by default. Indicates which agent sub-resource to expand. For example, if you wish to expand the &#x60;clusterMembers&#x60; sub-resource, pass the &#x60;?expand&#x3D;cluster-member&#x60; query. | 

### Return type

[**AgentDetails**](AgentDetails.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)

