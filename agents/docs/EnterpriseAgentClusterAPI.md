# EnterpriseAgentClusterAPI

All URIs are relative to *https://api.thousandeyes.com/v7*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AssignAgentToCluster**](EnterpriseAgentClusterAPI.md#AssignAgentToCluster) | **Post** /agents/{agentId}/cluster/assign | Add member to Enterprise Agent cluster
[**UnassignAgentFromCluster**](EnterpriseAgentClusterAPI.md#UnassignAgentFromCluster) | **Post** /agents/{agentId}/cluster/unassign | Remove member from Enterprise Agent cluster



## AssignAgentToCluster

> AgentDetails AssignAgentToCluster(agentId).AgentClusterAssignRequest(agentClusterAssignRequest).Aid(aid).Expand(expand).Execute()

Add member to Enterprise Agent cluster

Assigns agents to an Enterprise Agent cluster. If the agent specified by `agentId` in the URL path is not already part of a cluster, this operation creates a new cluster with that agent as the base member.

**Required permissions**

For access requirements that apply to all API operations, see [API access and permissions](https://developer.cisco.com/docs/thousandeyes/v7/authentication/#api-access-and-permissions).

This operation requires the *Edit agents in account group* permission (`SETTINGS_AGENTS_UPDATE`).

A JSON request body is required for this operation, even when creating a cluster with a single agent. To create a cluster from a single standalone agent, pass an empty `agents` array in the request body:

```
{ "agents": [] }
```

If no body is provided, the server returns a 400 Bad Request error.

The response is a single Enterprise Agent Cluster. The assigned agents become cluster members and can be returned using the `?expand=cluster-member` parameter.

Upon successful cluster creation, the response includes:

* Information about the new or updated cluster.

* Each cluster member receives a unique `memberId` within the cluster.

* The `memberId` is not linked to the original `agentId` used in the request URL or POST body.

* The cluster name is based on the agent whose `agentId` is specified in the request URL.

**Example: Creating a cluster from a single agent**

```
curl -X POST https://api.thousandeyes.com/v7/agents/64965/cluster/assign \
'{"agents":[]}' \
-H "content-type:application/json" \
-H "Authorization: Bearer $Bearer_token" 
````

**Example: Adding multiple agents to a cluster**

When adding multiple agents, the `{agentId}` specified in the URL path must not be included in the `agents` array. Only include additional agent IDs in the array.

```
curl https://api.thousandeyes.com/v7/agents/64965/cluster/assign \
'{"agents":[
  "2277",
  "1234"
]}' \
-H "content-type:application/json" \
-H "Authorization: Bearer $Bearer_token" 
````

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
	agentClusterAssignRequest := *agents.NewAgentClusterAssignRequest() // AgentClusterAssignRequest | 
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)
	expand := []agents.AgentDetailsExpand{agents.AgentDetailsExpand("cluster-member")} // []AgentDetailsExpand | Optional parameter, off by default. Indicates which agent sub-resource to expand. For example, if you wish to expand the `clusterMembers` sub-resource, pass the `?expand=cluster-member` query. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*agents.EnterpriseAgentClusterAPIService)(&apiClient.Common)

	resp, r, err := api.AssignAgentToCluster(agentId).AgentClusterAssignRequest(agentClusterAssignRequest).Aid(aid).Expand(expand).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EnterpriseAgentClusterAPI.AssignAgentToCluster`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `AssignAgentToCluster`: AgentDetails
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `EnterpriseAgentClusterAPI.AssignAgentToCluster`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**agentId** | **string** | Unique ID for the Enterprise Agent cluster to add new agents to. | 

### Other Parameters

Other parameters are passed through a pointer to a ApiAssignAgentToClusterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **agentClusterAssignRequest** | [**AgentClusterAssignRequest**](AgentClusterAssignRequest.md) |  | 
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


## UnassignAgentFromCluster

> CloudEnterpriseAgents UnassignAgentFromCluster(agentId).AgentClusterUnassignRequest(agentClusterUnassignRequest).Aid(aid).Expand(expand).Execute()

Remove member from Enterprise Agent cluster

Converts a cluster with a single or multiple Enterprise Agent members back to a standalone Enterprise Agent(s). This operation can also be used to remove one or more members from an Enterprise Agent cluster. Removed members revert to being standalone Enterprise Agents. If all members are removed from the cluster, the Enterprise Agent Cluster is deleted.

**Required permissions**

For access requirements that apply to all API operations, see [API access and permissions](https://developer.cisco.com/docs/thousandeyes/v7/authentication/#api-access-and-permissions).

This operation requires all of the following permissions:

* *Edit agents in account group* (`SETTINGS_AGENTS_UPDATE`)
* *Edit agent notifications* (`SETTINGS_AGENT_ALERT_RULES_UPDATE`)

The response is a list of agents, containing both the Enterprise Agent Cluster (if it still exists), and the removed members, now as standalone Enterprise Agents. This operation is exclusive to Enterprise Agent clusters.

On successful completion, the response contains the following information:

* The updated cluster information is provided in the response body, unless all members are removed from the cluster.

* Information about each removed member, now a standalone agent.

* When a non-last member is removed from the cluster, it receives a new `agentId` value. This new `agentId` is different from the `agentId` the agent had before joining the cluster, and it is also unrelated to the `memberId` value the agent had while being a part of the cluster.

* If all members are removed from the cluster, the cluster itself is converted back to a standalone Enterprise Agent too. Such standalone agent inherits the old cluster’s `agentId` value. The last `memberId` listed in the POST body inherits the cluster’s `agentId` value.

**Example - removing a single member**
```
curl -X POST https://api.thousandeyes.com/v7/agents/64965/cluster/unassign   \
'{"members":["55974"]}' \
-H "content-type:application/json" \
-H "Authorization: Bearer $Bearer_token" 
```

**Example - removing multiple members**
```
curl https://api.thousandeyes.com/v7/agents/64965/cluster/unassign \
'{"members":[
    "55974",
    "12313"]
 }' \
-H "content-type:application/json" \
-H "Authorization: Bearer $Bearer_token" 
```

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
	agentId := "281474976710706" // string | Unique ID for the Enterprise Agent cluster to remove agents from.
	agentClusterUnassignRequest := *agents.NewAgentClusterUnassignRequest() // AgentClusterUnassignRequest | 
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)
	expand := []agents.AgentDetailsExpand{agents.AgentDetailsExpand("cluster-member")} // []AgentDetailsExpand | Optional parameter, off by default. Indicates which agent sub-resource to expand. For example, if you wish to expand the `clusterMembers` sub-resource, pass the `?expand=cluster-member` query. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*agents.EnterpriseAgentClusterAPIService)(&apiClient.Common)

	resp, r, err := api.UnassignAgentFromCluster(agentId).AgentClusterUnassignRequest(agentClusterUnassignRequest).Aid(aid).Expand(expand).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EnterpriseAgentClusterAPI.UnassignAgentFromCluster`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `UnassignAgentFromCluster`: CloudEnterpriseAgents
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `EnterpriseAgentClusterAPI.UnassignAgentFromCluster`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**agentId** | **string** | Unique ID for the Enterprise Agent cluster to remove agents from. | 

### Other Parameters

Other parameters are passed through a pointer to a ApiUnassignAgentFromClusterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **agentClusterUnassignRequest** | [**AgentClusterUnassignRequest**](AgentClusterUnassignRequest.md) |  | 
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 
 **expand** | [**[]AgentDetailsExpand**](AgentDetailsExpand.md) | Optional parameter, off by default. Indicates which agent sub-resource to expand. For example, if you wish to expand the &#x60;clusterMembers&#x60; sub-resource, pass the &#x60;?expand&#x3D;cluster-member&#x60; query. | 

### Return type

[**CloudEnterpriseAgents**](CloudEnterpriseAgents.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)

