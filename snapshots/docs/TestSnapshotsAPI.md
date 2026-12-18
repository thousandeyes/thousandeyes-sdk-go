# TestSnapshotsAPI

All URIs are relative to *https://api.thousandeyes.com/v7*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateTestSnapshot**](TestSnapshotsAPI.md#CreateTestSnapshot) | **Post** /tests/{testId}/snapshot | Create test snapshot



## CreateTestSnapshot

> SnapshotResponse CreateTestSnapshot(testId).SnapshotRequest(snapshotRequest).Aid(aid).Execute()

Create test snapshot

This operation creates a test snapshot based on the properties provided in the POST data.

* To use this endpoint, you need the `Create snapshot shares` permission.
* You can create a maximum of 5 snapshots per organization within a 5-minute interval.
* Snapshots generated through this operation have a 30-day expiration period.
* The time range specified with the `from` and `to` parameters must adhere to one of the following intervals: 1, 2, 4, 6, 12, 24, or 48 hours.
* The `endDate` field of the snapshot must be set to the present or a past date.
* Certain regions may not have public snapshots enabled for compliance reasons. In that case you will get a 403 Forbidden as a response.

**Note**: This operation does not support the creation of operation Agent snapshots.


### Example

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
    "time"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/snapshots"
)

func main() {
	testId := "202701" // string | Test ID
	snapshotRequest := *snapshots.NewSnapshotRequest("Snapshot created through API", time.Now(), time.Now()) // SnapshotRequest | 
	aid := "1234" // string | A unique identifier associated with your account group. You can retrieve your `AccountGroupId` from the `/account-groups` endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. (optional)

	configuration := client.NewConfiguration().WithAuthToken("<bearer-token>")
	apiClient := client.NewAPIClient(configuration)

	api := (*snapshots.TestSnapshotsAPIService)(&apiClient.Common)

	resp, r, err := api.CreateTestSnapshot(testId).SnapshotRequest(snapshotRequest).Aid(aid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TestSnapshotsAPI.CreateTestSnapshot`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		return
	}
	// response from `CreateTestSnapshot`: SnapshotResponse
	respJSON, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "Response from `TestSnapshotsAPI.CreateTestSnapshot`: %v\n", string(respJSON))
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**testId** | **string** | Test ID | 

### Other Parameters

Other parameters are passed through a pointer to a ApiCreateTestSnapshotRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **snapshotRequest** | [**SnapshotRequest**](SnapshotRequest.md) |  | 
 **aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. Note that you must be assigned to the target account group. Specifying this parameter without being assigned to the target account group will result in an error response. | 

### Return type

[**SnapshotResponse**](SnapshotResponse.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/hal+json, application/json, application/problem+json

Per-operation overrides: `Options`, `WithContext`, `WithHeader`, `WithHeaderValues`, `WithBearerToken`, `WithContentType`, and `WithAccept`. These methods customize one call through `client.CallOptions` without changing shared client configuration.

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)[[Back to README]](../README.md)

