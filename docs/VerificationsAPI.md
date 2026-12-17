# \VerificationsAPI

All URIs are relative to *https://addressproofs.com/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CancelVerification**](VerificationsAPI.md#CancelVerification) | **Post** /verifications/{id}/cancel | Cancel a pending verification
[**CheckVerificationCoverage**](VerificationsAPI.md#CheckVerificationCoverage) | **Get** /verifications/{id}/covers | Check whether a verified proof covers an address
[**CreateVerification**](VerificationsAPI.md#CreateVerification) | **Post** /verifications | Create a verification
[**GetVerification**](VerificationsAPI.md#GetVerification) | **Get** /verifications/{id} | Get a verification
[**GetVerificationEvidence**](VerificationsAPI.md#GetVerificationEvidence) | **Get** /verifications/{id}/evidence | Get the signed evidence bundle
[**GetVerificationScreenshot**](VerificationsAPI.md#GetVerificationScreenshot) | **Get** /verifications/{id}/screenshot | Download the customer&#39;s screenshot
[**ListVerifications**](VerificationsAPI.md#ListVerifications) | **Get** /verifications | List verifications
[**ReviewVerification**](VerificationsAPI.md#ReviewVerification) | **Post** /verifications/{id}/review | Approve or reject a verification that needs review



## CancelVerification

> Verification CancelVerification(ctx, id).Execute()

Cancel a pending verification



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/addressproofs/addressproofs-go"
)

func main() {
	id := "ver_3kQ9mT2xLp8VwR4nYc6b" // string | The verification id (ver_…).

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VerificationsAPI.CancelVerification(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VerificationsAPI.CancelVerification``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CancelVerification`: Verification
	fmt.Fprintf(os.Stdout, "Response from `VerificationsAPI.CancelVerification`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | The verification id (ver_…). | 

### Other Parameters

Other parameters are passed through a pointer to a apiCancelVerificationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**Verification**](Verification.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CheckVerificationCoverage

> Coverage CheckVerificationCoverage(ctx, id).Address(address).MaxIndex(maxIndex).Execute()

Check whether a verified proof covers an address



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/addressproofs/addressproofs-go"
)

func main() {
	id := "ver_3kQ9mT2xLp8VwR4nYc6b" // string | The verification id (ver_…).
	address := "address_example" // string | 
	maxIndex := int32(56) // int32 |  (optional) (default to 1000)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VerificationsAPI.CheckVerificationCoverage(context.Background(), id).Address(address).MaxIndex(maxIndex).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VerificationsAPI.CheckVerificationCoverage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CheckVerificationCoverage`: Coverage
	fmt.Fprintf(os.Stdout, "Response from `VerificationsAPI.CheckVerificationCoverage`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | The verification id (ver_…). | 

### Other Parameters

Other parameters are passed through a pointer to a apiCheckVerificationCoverageRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **address** | **string** |  | 
 **maxIndex** | **int32** |  | [default to 1000]

### Return type

[**Coverage**](Coverage.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateVerification

> Verification CreateVerification(ctx).CreateVerificationRequest(createVerificationRequest).Execute()

Create a verification



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/addressproofs/addressproofs-go"
)

func main() {
	createVerificationRequest := *openapiclient.NewCreateVerificationRequest("cust_8213") // CreateVerificationRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VerificationsAPI.CreateVerification(context.Background()).CreateVerificationRequest(createVerificationRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VerificationsAPI.CreateVerification``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateVerification`: Verification
	fmt.Fprintf(os.Stdout, "Response from `VerificationsAPI.CreateVerification`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateVerificationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **createVerificationRequest** | [**CreateVerificationRequest**](CreateVerificationRequest.md) |  | 

### Return type

[**Verification**](Verification.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetVerification

> Verification GetVerification(ctx, id).Execute()

Get a verification

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/addressproofs/addressproofs-go"
)

func main() {
	id := "ver_3kQ9mT2xLp8VwR4nYc6b" // string | The verification id (ver_…).

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VerificationsAPI.GetVerification(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VerificationsAPI.GetVerification``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetVerification`: Verification
	fmt.Fprintf(os.Stdout, "Response from `VerificationsAPI.GetVerification`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | The verification id (ver_…). | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetVerificationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**Verification**](Verification.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetVerificationEvidence

> EvidenceBundle GetVerificationEvidence(ctx, id).Execute()

Get the signed evidence bundle



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/addressproofs/addressproofs-go"
)

func main() {
	id := "ver_3kQ9mT2xLp8VwR4nYc6b" // string | The verification id (ver_…).

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VerificationsAPI.GetVerificationEvidence(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VerificationsAPI.GetVerificationEvidence``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetVerificationEvidence`: EvidenceBundle
	fmt.Fprintf(os.Stdout, "Response from `VerificationsAPI.GetVerificationEvidence`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | The verification id (ver_…). | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetVerificationEvidenceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**EvidenceBundle**](EvidenceBundle.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetVerificationScreenshot

> *os.File GetVerificationScreenshot(ctx, id).Execute()

Download the customer's screenshot



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/addressproofs/addressproofs-go"
)

func main() {
	id := "ver_3kQ9mT2xLp8VwR4nYc6b" // string | The verification id (ver_…).

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VerificationsAPI.GetVerificationScreenshot(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VerificationsAPI.GetVerificationScreenshot``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetVerificationScreenshot`: *os.File
	fmt.Fprintf(os.Stdout, "Response from `VerificationsAPI.GetVerificationScreenshot`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | The verification id (ver_…). | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetVerificationScreenshotRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[***os.File**](*os.File.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: image/jpeg, image/png, image/webp, application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListVerifications

> VerificationList ListVerifications(ctx).Status(status).CustomerRef(customerRef).Limit(limit).Cursor(cursor).Execute()

List verifications



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/addressproofs/addressproofs-go"
)

func main() {
	status := openapiclient.VerificationStatus("pending") // VerificationStatus |  (optional)
	customerRef := "customerRef_example" // string |  (optional)
	limit := int32(56) // int32 |  (optional) (default to 25)
	cursor := "cursor_example" // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VerificationsAPI.ListVerifications(context.Background()).Status(status).CustomerRef(customerRef).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VerificationsAPI.ListVerifications``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListVerifications`: VerificationList
	fmt.Fprintf(os.Stdout, "Response from `VerificationsAPI.ListVerifications`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListVerificationsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **status** | [**VerificationStatus**](VerificationStatus.md) |  | 
 **customerRef** | **string** |  | 
 **limit** | **int32** |  | [default to 25]
 **cursor** | **string** |  | 

### Return type

[**VerificationList**](VerificationList.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ReviewVerification

> Verification ReviewVerification(ctx, id).ReviewRequest(reviewRequest).Execute()

Approve or reject a verification that needs review



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/addressproofs/addressproofs-go"
)

func main() {
	id := "ver_3kQ9mT2xLp8VwR4nYc6b" // string | The verification id (ver_…).
	reviewRequest := *openapiclient.NewReviewRequest("Decision_example") // ReviewRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VerificationsAPI.ReviewVerification(context.Background(), id).ReviewRequest(reviewRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VerificationsAPI.ReviewVerification``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ReviewVerification`: Verification
	fmt.Fprintf(os.Stdout, "Response from `VerificationsAPI.ReviewVerification`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | The verification id (ver_…). | 

### Other Parameters

Other parameters are passed through a pointer to a apiReviewVerificationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **reviewRequest** | [**ReviewRequest**](ReviewRequest.md) |  | 

### Return type

[**Verification**](Verification.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

