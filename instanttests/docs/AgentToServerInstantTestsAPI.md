# AgentToServerInstantTestsAPI

All URIs are relative to *https://api.thousandeyes.com/v7*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateAgentToServerInstantTest**](AgentToServerInstantTestsAPI.md#CreateAgentToServerInstantTest) | **Post** /tests/agent-to-server/instant | Create agent-to-server instant test



## CreateAgentToServerInstantTest

> AgentToServerInstantTestResponse CreateAgentToServerInstantTest().AgentToServerInstantTestRequest(agentToServerInstantTestRequest).Aid(aid).Expand(expand).Execute()

Create agent-to-server instant test

Creates and runs a new agent-to-server instant test.

### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/thousandeyes/thousandeyes-sdk-go/v4/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v4/instanttests"
)

func main() {
	agentToServerInstantTestRequest := *instanttests.NewAgentToServerInstantTestRequest("www.thousandeyes.com:80", []instanttests.TestAgentWithSourceIpAddress{*instanttests.NewTestAgentWithSourceIpAddress()}) // AgentToServerInstantTestRequest | 
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)
	expand := []instanttests.ExpandInstantTestOptions{instanttests.ExpandInstantTestOptions("agent")} // []ExpandInstantTestOptions | (Optional) Indicates if the test sub-resources should be expanded. Defaults to no expansion. To expand the `agents` sub-resource, use the query `?expand=agent`. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*instanttests.AgentToServerInstantTestsAPIService)(&apiClient.Common)

	resp, r, err := api.CreateAgentToServerInstantTest().AgentToServerInstantTestRequest(agentToServerInstantTestRequest).Aid(aid).Expand(expand).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentToServerInstantTestsAPI.CreateAgentToServerInstantTest`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `CreateAgentToServerInstantTest`: AgentToServerInstantTestResponse
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `AgentToServerInstantTestsAPI.CreateAgentToServerInstantTest`: %v\n", string(respJSON))
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a ApiCreateAgentToServerInstantTestRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **agentToServerInstantTestRequest** | [**AgentToServerInstantTestRequest**](AgentToServerInstantTestRequest.md) |  | 
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 
 **expand** | [**[]ExpandInstantTestOptions**](ExpandInstantTestOptions.md) | (Optional) Indicates if the test sub-resources should be expanded. Defaults to no expansion. To expand the &#x60;agents&#x60; sub-resource, use the query &#x60;?expand&#x3D;agent&#x60;. | 

### Return type

[**AgentToServerInstantTestResponse**](AgentToServerInstantTestResponse.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)

