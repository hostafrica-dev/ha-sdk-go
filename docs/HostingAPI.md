# \HostingAPI

All URIs are relative to *https://api.hostafrica.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**HostingCronList**](HostingAPI.md#HostingCronList) | **Post** /hosting/list-crons | 
[**HostingDatabasesCreate**](HostingAPI.md#HostingDatabasesCreate) | **Post** /hosting/create-database | 
[**HostingDatabasesCreateWithUser**](HostingAPI.md#HostingDatabasesCreateWithUser) | **Post** /hosting/create-database-with-user | 
[**HostingDatabasesGet**](HostingAPI.md#HostingDatabasesGet) | **Post** /hosting/get-database | 
[**HostingDatabasesList**](HostingAPI.md#HostingDatabasesList) | **Post** /hosting/list-databases | 
[**HostingDbUserCreate**](HostingAPI.md#HostingDbUserCreate) | **Post** /hosting/create-db-user | 
[**HostingDbUserGet**](HostingAPI.md#HostingDbUserGet) | **Post** /hosting/get-db-user | 
[**HostingDbUserList**](HostingAPI.md#HostingDbUserList) | **Post** /hosting/list-db-users | 
[**HostingDbUserListDatabases**](HostingAPI.md#HostingDbUserListDatabases) | **Post** /hosting/list-db-user-databases | 
[**HostingDbUserListForDatabase**](HostingAPI.md#HostingDbUserListForDatabase) | **Post** /hosting/list-db-users-for-database | 
[**HostingFilemanagerDownload**](HostingAPI.md#HostingFilemanagerDownload) | **Post** /hosting/download-file | 
[**HostingFilemanagerList**](HostingAPI.md#HostingFilemanagerList) | **Post** /hosting/list-files | 
[**HostingFilemanagerMkdir**](HostingAPI.md#HostingFilemanagerMkdir) | **Post** /hosting/create-directory | 
[**HostingFilemanagerStat**](HostingAPI.md#HostingFilemanagerStat) | **Post** /hosting/get-file-stat | 
[**HostingFilemanagerUpload**](HostingAPI.md#HostingFilemanagerUpload) | **Post** /hosting/upload-file | 
[**HostingPopCreate**](HostingAPI.md#HostingPopCreate) | **Post** /hosting/create-email | 
[**HostingPopList**](HostingAPI.md#HostingPopList) | **Post** /hosting/list-emails | 
[**HostingPopModify**](HostingAPI.md#HostingPopModify) | **Post** /hosting/update-email | 
[**HostingPopQuota**](HostingAPI.md#HostingPopQuota) | **Post** /hosting/get-email-quota | 
[**HostingSession**](HostingAPI.md#HostingSession) | **Post** /hosting/get-session | 
[**HostingSessionState**](HostingAPI.md#HostingSessionState) | **Post** /hosting/get-session-state | 
[**HostingSessionUserConfig**](HostingAPI.md#HostingSessionUserConfig) | **Post** /hosting/get-session-user-config | 
[**HostingSessionUserUsage**](HostingAPI.md#HostingSessionUserUsage) | **Post** /hosting/get-session-user-usage | 
[**HostingSiteBackupCreate**](HostingAPI.md#HostingSiteBackupCreate) | **Post** /hosting/create-site-backup | 
[**HostingSiteBackupList**](HostingAPI.md#HostingSiteBackupList) | **Post** /hosting/list-site-backups | 
[**HostingSubdomainCreate**](HostingAPI.md#HostingSubdomainCreate) | **Post** /hosting/create-subdomain | 
[**HostingSubdomainList**](HostingAPI.md#HostingSubdomainList) | **Post** /hosting/list-subdomains | 
[**HostingWordpressLocations**](HostingAPI.md#HostingWordpressLocations) | **Post** /hosting/list-wordpress-locations | 
[**HostingWordpressLocationsLocationIdConfig**](HostingAPI.md#HostingWordpressLocationsLocationIdConfig) | **Post** /hosting/get-wordpress-config | 
[**HostingWordpressLocationsLocationIdOptions**](HostingAPI.md#HostingWordpressLocationsLocationIdOptions) | **Post** /hosting/get-wordpress-options | 
[**HostingWordpressLocationsLocationIdUsers**](HostingAPI.md#HostingWordpressLocationsLocationIdUsers) | **Post** /hosting/list-wordpress-users | 
[**HostingWordpressLocationsLocationIdWordpress**](HostingAPI.md#HostingWordpressLocationsLocationIdWordpress) | **Post** /hosting/get-wordpress | 



## HostingCronList

> HostingCronListResponseContent HostingCronList(ctx).HostingCronListRequestContent(hostingCronListRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingCronListRequestContent := *openapiclient.NewHostingCronListRequestContent("ServiceId_example") // HostingCronListRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingCronList(context.Background()).HostingCronListRequestContent(hostingCronListRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingCronList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingCronList`: HostingCronListResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingCronList`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingCronListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingCronListRequestContent** | [**HostingCronListRequestContent**](HostingCronListRequestContent.md) |  | 

### Return type

[**HostingCronListResponseContent**](HostingCronListResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingDatabasesCreate

> HostingDatabasesCreateResponseContent HostingDatabasesCreate(ctx).HostingDatabasesCreateRequestContent(hostingDatabasesCreateRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingDatabasesCreateRequestContent := *openapiclient.NewHostingDatabasesCreateRequestContent("ServiceId_example", "Database_example") // HostingDatabasesCreateRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingDatabasesCreate(context.Background()).HostingDatabasesCreateRequestContent(hostingDatabasesCreateRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingDatabasesCreate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingDatabasesCreate`: HostingDatabasesCreateResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingDatabasesCreate`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingDatabasesCreateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingDatabasesCreateRequestContent** | [**HostingDatabasesCreateRequestContent**](HostingDatabasesCreateRequestContent.md) |  | 

### Return type

[**HostingDatabasesCreateResponseContent**](HostingDatabasesCreateResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingDatabasesCreateWithUser

> HostingDatabasesCreateWithUserResponseContent HostingDatabasesCreateWithUser(ctx).HostingDatabasesCreateWithUserRequestContent(hostingDatabasesCreateWithUserRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingDatabasesCreateWithUserRequestContent := *openapiclient.NewHostingDatabasesCreateWithUserRequestContent("ServiceId_example", "Database_example") // HostingDatabasesCreateWithUserRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingDatabasesCreateWithUser(context.Background()).HostingDatabasesCreateWithUserRequestContent(hostingDatabasesCreateWithUserRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingDatabasesCreateWithUser``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingDatabasesCreateWithUser`: HostingDatabasesCreateWithUserResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingDatabasesCreateWithUser`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingDatabasesCreateWithUserRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingDatabasesCreateWithUserRequestContent** | [**HostingDatabasesCreateWithUserRequestContent**](HostingDatabasesCreateWithUserRequestContent.md) |  | 

### Return type

[**HostingDatabasesCreateWithUserResponseContent**](HostingDatabasesCreateWithUserResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingDatabasesGet

> HostingDatabasesGetResponseContent HostingDatabasesGet(ctx).HostingDatabasesGetRequestContent(hostingDatabasesGetRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingDatabasesGetRequestContent := *openapiclient.NewHostingDatabasesGetRequestContent("ServiceId_example", "Database_example") // HostingDatabasesGetRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingDatabasesGet(context.Background()).HostingDatabasesGetRequestContent(hostingDatabasesGetRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingDatabasesGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingDatabasesGet`: HostingDatabasesGetResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingDatabasesGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingDatabasesGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingDatabasesGetRequestContent** | [**HostingDatabasesGetRequestContent**](HostingDatabasesGetRequestContent.md) |  | 

### Return type

[**HostingDatabasesGetResponseContent**](HostingDatabasesGetResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingDatabasesList

> HostingDatabasesListResponseContent HostingDatabasesList(ctx).HostingDatabasesListRequestContent(hostingDatabasesListRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingDatabasesListRequestContent := *openapiclient.NewHostingDatabasesListRequestContent("ServiceId_example") // HostingDatabasesListRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingDatabasesList(context.Background()).HostingDatabasesListRequestContent(hostingDatabasesListRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingDatabasesList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingDatabasesList`: HostingDatabasesListResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingDatabasesList`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingDatabasesListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingDatabasesListRequestContent** | [**HostingDatabasesListRequestContent**](HostingDatabasesListRequestContent.md) |  | 

### Return type

[**HostingDatabasesListResponseContent**](HostingDatabasesListResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingDbUserCreate

> HostingDbUserCreateResponseContent HostingDbUserCreate(ctx).HostingDbUserCreateRequestContent(hostingDbUserCreateRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingDbUserCreateRequestContent := *openapiclient.NewHostingDbUserCreateRequestContent("ServiceId_example", "Dbuser_example") // HostingDbUserCreateRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingDbUserCreate(context.Background()).HostingDbUserCreateRequestContent(hostingDbUserCreateRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingDbUserCreate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingDbUserCreate`: HostingDbUserCreateResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingDbUserCreate`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingDbUserCreateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingDbUserCreateRequestContent** | [**HostingDbUserCreateRequestContent**](HostingDbUserCreateRequestContent.md) |  | 

### Return type

[**HostingDbUserCreateResponseContent**](HostingDbUserCreateResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingDbUserGet

> HostingDbUserGetResponseContent HostingDbUserGet(ctx).HostingDbUserGetRequestContent(hostingDbUserGetRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingDbUserGetRequestContent := *openapiclient.NewHostingDbUserGetRequestContent("ServiceId_example", "Dbuser_example") // HostingDbUserGetRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingDbUserGet(context.Background()).HostingDbUserGetRequestContent(hostingDbUserGetRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingDbUserGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingDbUserGet`: HostingDbUserGetResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingDbUserGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingDbUserGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingDbUserGetRequestContent** | [**HostingDbUserGetRequestContent**](HostingDbUserGetRequestContent.md) |  | 

### Return type

[**HostingDbUserGetResponseContent**](HostingDbUserGetResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingDbUserList

> HostingDbUserListResponseContent HostingDbUserList(ctx).HostingDbUserListRequestContent(hostingDbUserListRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingDbUserListRequestContent := *openapiclient.NewHostingDbUserListRequestContent("ServiceId_example") // HostingDbUserListRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingDbUserList(context.Background()).HostingDbUserListRequestContent(hostingDbUserListRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingDbUserList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingDbUserList`: HostingDbUserListResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingDbUserList`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingDbUserListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingDbUserListRequestContent** | [**HostingDbUserListRequestContent**](HostingDbUserListRequestContent.md) |  | 

### Return type

[**HostingDbUserListResponseContent**](HostingDbUserListResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingDbUserListDatabases

> HostingDbUserListDatabasesResponseContent HostingDbUserListDatabases(ctx).HostingDbUserListDatabasesRequestContent(hostingDbUserListDatabasesRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingDbUserListDatabasesRequestContent := *openapiclient.NewHostingDbUserListDatabasesRequestContent("ServiceId_example", "Dbuser_example") // HostingDbUserListDatabasesRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingDbUserListDatabases(context.Background()).HostingDbUserListDatabasesRequestContent(hostingDbUserListDatabasesRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingDbUserListDatabases``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingDbUserListDatabases`: HostingDbUserListDatabasesResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingDbUserListDatabases`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingDbUserListDatabasesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingDbUserListDatabasesRequestContent** | [**HostingDbUserListDatabasesRequestContent**](HostingDbUserListDatabasesRequestContent.md) |  | 

### Return type

[**HostingDbUserListDatabasesResponseContent**](HostingDbUserListDatabasesResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingDbUserListForDatabase

> HostingDbUserListForDatabaseResponseContent HostingDbUserListForDatabase(ctx).HostingDbUserListForDatabaseRequestContent(hostingDbUserListForDatabaseRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingDbUserListForDatabaseRequestContent := *openapiclient.NewHostingDbUserListForDatabaseRequestContent("ServiceId_example", "Database_example") // HostingDbUserListForDatabaseRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingDbUserListForDatabase(context.Background()).HostingDbUserListForDatabaseRequestContent(hostingDbUserListForDatabaseRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingDbUserListForDatabase``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingDbUserListForDatabase`: HostingDbUserListForDatabaseResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingDbUserListForDatabase`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingDbUserListForDatabaseRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingDbUserListForDatabaseRequestContent** | [**HostingDbUserListForDatabaseRequestContent**](HostingDbUserListForDatabaseRequestContent.md) |  | 

### Return type

[**HostingDbUserListForDatabaseResponseContent**](HostingDbUserListForDatabaseResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingFilemanagerDownload

> HostingFilemanagerDownloadResponseContent HostingFilemanagerDownload(ctx).HostingFilemanagerDownloadRequestContent(hostingFilemanagerDownloadRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingFilemanagerDownloadRequestContent := *openapiclient.NewHostingFilemanagerDownloadRequestContent("ServiceId_example", "Path_example") // HostingFilemanagerDownloadRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingFilemanagerDownload(context.Background()).HostingFilemanagerDownloadRequestContent(hostingFilemanagerDownloadRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingFilemanagerDownload``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingFilemanagerDownload`: HostingFilemanagerDownloadResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingFilemanagerDownload`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingFilemanagerDownloadRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingFilemanagerDownloadRequestContent** | [**HostingFilemanagerDownloadRequestContent**](HostingFilemanagerDownloadRequestContent.md) |  | 

### Return type

[**HostingFilemanagerDownloadResponseContent**](HostingFilemanagerDownloadResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingFilemanagerList

> HostingFilemanagerListResponseContent HostingFilemanagerList(ctx).HostingFilemanagerListRequestContent(hostingFilemanagerListRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingFilemanagerListRequestContent := *openapiclient.NewHostingFilemanagerListRequestContent("ServiceId_example") // HostingFilemanagerListRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingFilemanagerList(context.Background()).HostingFilemanagerListRequestContent(hostingFilemanagerListRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingFilemanagerList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingFilemanagerList`: HostingFilemanagerListResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingFilemanagerList`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingFilemanagerListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingFilemanagerListRequestContent** | [**HostingFilemanagerListRequestContent**](HostingFilemanagerListRequestContent.md) |  | 

### Return type

[**HostingFilemanagerListResponseContent**](HostingFilemanagerListResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingFilemanagerMkdir

> HostingFilemanagerMkdirResponseContent HostingFilemanagerMkdir(ctx).HostingFilemanagerMkdirRequestContent(hostingFilemanagerMkdirRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingFilemanagerMkdirRequestContent := *openapiclient.NewHostingFilemanagerMkdirRequestContent("ServiceId_example", "Path_example") // HostingFilemanagerMkdirRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingFilemanagerMkdir(context.Background()).HostingFilemanagerMkdirRequestContent(hostingFilemanagerMkdirRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingFilemanagerMkdir``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingFilemanagerMkdir`: HostingFilemanagerMkdirResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingFilemanagerMkdir`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingFilemanagerMkdirRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingFilemanagerMkdirRequestContent** | [**HostingFilemanagerMkdirRequestContent**](HostingFilemanagerMkdirRequestContent.md) |  | 

### Return type

[**HostingFilemanagerMkdirResponseContent**](HostingFilemanagerMkdirResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingFilemanagerStat

> HostingFilemanagerStatResponseContent HostingFilemanagerStat(ctx).HostingFilemanagerStatRequestContent(hostingFilemanagerStatRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingFilemanagerStatRequestContent := *openapiclient.NewHostingFilemanagerStatRequestContent("ServiceId_example", "Path_example") // HostingFilemanagerStatRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingFilemanagerStat(context.Background()).HostingFilemanagerStatRequestContent(hostingFilemanagerStatRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingFilemanagerStat``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingFilemanagerStat`: HostingFilemanagerStatResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingFilemanagerStat`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingFilemanagerStatRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingFilemanagerStatRequestContent** | [**HostingFilemanagerStatRequestContent**](HostingFilemanagerStatRequestContent.md) |  | 

### Return type

[**HostingFilemanagerStatResponseContent**](HostingFilemanagerStatResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingFilemanagerUpload

> HostingFilemanagerUploadResponseContent HostingFilemanagerUpload(ctx).HostingFilemanagerUploadRequestContent(hostingFilemanagerUploadRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingFilemanagerUploadRequestContent := *openapiclient.NewHostingFilemanagerUploadRequestContent("ServiceId_example", "Dir_example", "Name_example") // HostingFilemanagerUploadRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingFilemanagerUpload(context.Background()).HostingFilemanagerUploadRequestContent(hostingFilemanagerUploadRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingFilemanagerUpload``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingFilemanagerUpload`: HostingFilemanagerUploadResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingFilemanagerUpload`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingFilemanagerUploadRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingFilemanagerUploadRequestContent** | [**HostingFilemanagerUploadRequestContent**](HostingFilemanagerUploadRequestContent.md) |  | 

### Return type

[**HostingFilemanagerUploadResponseContent**](HostingFilemanagerUploadResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingPopCreate

> HostingPopCreateResponseContent HostingPopCreate(ctx).HostingPopCreateRequestContent(hostingPopCreateRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingPopCreateRequestContent := *openapiclient.NewHostingPopCreateRequestContent("ServiceId_example", "Domain_example", "User_example") // HostingPopCreateRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingPopCreate(context.Background()).HostingPopCreateRequestContent(hostingPopCreateRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingPopCreate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingPopCreate`: HostingPopCreateResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingPopCreate`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingPopCreateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingPopCreateRequestContent** | [**HostingPopCreateRequestContent**](HostingPopCreateRequestContent.md) |  | 

### Return type

[**HostingPopCreateResponseContent**](HostingPopCreateResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingPopList

> HostingPopListResponseContent HostingPopList(ctx).HostingPopListRequestContent(hostingPopListRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingPopListRequestContent := *openapiclient.NewHostingPopListRequestContent("ServiceId_example", "Domain_example") // HostingPopListRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingPopList(context.Background()).HostingPopListRequestContent(hostingPopListRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingPopList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingPopList`: HostingPopListResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingPopList`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingPopListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingPopListRequestContent** | [**HostingPopListRequestContent**](HostingPopListRequestContent.md) |  | 

### Return type

[**HostingPopListResponseContent**](HostingPopListResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingPopModify

> HostingPopModifyResponseContent HostingPopModify(ctx).HostingPopModifyRequestContent(hostingPopModifyRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingPopModifyRequestContent := *openapiclient.NewHostingPopModifyRequestContent("ServiceId_example", "Domain_example", "User_example", "Quota_example") // HostingPopModifyRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingPopModify(context.Background()).HostingPopModifyRequestContent(hostingPopModifyRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingPopModify``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingPopModify`: HostingPopModifyResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingPopModify`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingPopModifyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingPopModifyRequestContent** | [**HostingPopModifyRequestContent**](HostingPopModifyRequestContent.md) |  | 

### Return type

[**HostingPopModifyResponseContent**](HostingPopModifyResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingPopQuota

> HostingPopQuotaResponseContent HostingPopQuota(ctx).HostingPopQuotaRequestContent(hostingPopQuotaRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingPopQuotaRequestContent := *openapiclient.NewHostingPopQuotaRequestContent("ServiceId_example", "Domain_example", "User_example") // HostingPopQuotaRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingPopQuota(context.Background()).HostingPopQuotaRequestContent(hostingPopQuotaRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingPopQuota``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingPopQuota`: HostingPopQuotaResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingPopQuota`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingPopQuotaRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingPopQuotaRequestContent** | [**HostingPopQuotaRequestContent**](HostingPopQuotaRequestContent.md) |  | 

### Return type

[**HostingPopQuotaResponseContent**](HostingPopQuotaResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingSession

> HostingSessionResponseContent HostingSession(ctx).HostingSessionRequestContent(hostingSessionRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingSessionRequestContent := *openapiclient.NewHostingSessionRequestContent("ServiceId_example") // HostingSessionRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingSession(context.Background()).HostingSessionRequestContent(hostingSessionRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingSession``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingSession`: HostingSessionResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingSession`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingSessionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingSessionRequestContent** | [**HostingSessionRequestContent**](HostingSessionRequestContent.md) |  | 

### Return type

[**HostingSessionResponseContent**](HostingSessionResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingSessionState

> HostingSessionStateResponseContent HostingSessionState(ctx).HostingSessionStateRequestContent(hostingSessionStateRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingSessionStateRequestContent := *openapiclient.NewHostingSessionStateRequestContent("ServiceId_example") // HostingSessionStateRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingSessionState(context.Background()).HostingSessionStateRequestContent(hostingSessionStateRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingSessionState``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingSessionState`: HostingSessionStateResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingSessionState`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingSessionStateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingSessionStateRequestContent** | [**HostingSessionStateRequestContent**](HostingSessionStateRequestContent.md) |  | 

### Return type

[**HostingSessionStateResponseContent**](HostingSessionStateResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingSessionUserConfig

> HostingSessionUserConfigResponseContent HostingSessionUserConfig(ctx).HostingSessionUserConfigRequestContent(hostingSessionUserConfigRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingSessionUserConfigRequestContent := *openapiclient.NewHostingSessionUserConfigRequestContent("ServiceId_example") // HostingSessionUserConfigRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingSessionUserConfig(context.Background()).HostingSessionUserConfigRequestContent(hostingSessionUserConfigRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingSessionUserConfig``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingSessionUserConfig`: HostingSessionUserConfigResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingSessionUserConfig`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingSessionUserConfigRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingSessionUserConfigRequestContent** | [**HostingSessionUserConfigRequestContent**](HostingSessionUserConfigRequestContent.md) |  | 

### Return type

[**HostingSessionUserConfigResponseContent**](HostingSessionUserConfigResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingSessionUserUsage

> HostingSessionUserUsageResponseContent HostingSessionUserUsage(ctx).HostingSessionUserUsageRequestContent(hostingSessionUserUsageRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingSessionUserUsageRequestContent := *openapiclient.NewHostingSessionUserUsageRequestContent("ServiceId_example") // HostingSessionUserUsageRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingSessionUserUsage(context.Background()).HostingSessionUserUsageRequestContent(hostingSessionUserUsageRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingSessionUserUsage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingSessionUserUsage`: HostingSessionUserUsageResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingSessionUserUsage`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingSessionUserUsageRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingSessionUserUsageRequestContent** | [**HostingSessionUserUsageRequestContent**](HostingSessionUserUsageRequestContent.md) |  | 

### Return type

[**HostingSessionUserUsageResponseContent**](HostingSessionUserUsageResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingSiteBackupCreate

> HostingSiteBackupCreateResponseContent HostingSiteBackupCreate(ctx).HostingSiteBackupCreateRequestContent(hostingSiteBackupCreateRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingSiteBackupCreateRequestContent := *openapiclient.NewHostingSiteBackupCreateRequestContent("ServiceId_example", "Domain_example") // HostingSiteBackupCreateRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingSiteBackupCreate(context.Background()).HostingSiteBackupCreateRequestContent(hostingSiteBackupCreateRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingSiteBackupCreate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingSiteBackupCreate`: HostingSiteBackupCreateResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingSiteBackupCreate`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingSiteBackupCreateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingSiteBackupCreateRequestContent** | [**HostingSiteBackupCreateRequestContent**](HostingSiteBackupCreateRequestContent.md) |  | 

### Return type

[**HostingSiteBackupCreateResponseContent**](HostingSiteBackupCreateResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingSiteBackupList

> HostingSiteBackupListResponseContent HostingSiteBackupList(ctx).HostingSiteBackupListRequestContent(hostingSiteBackupListRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingSiteBackupListRequestContent := *openapiclient.NewHostingSiteBackupListRequestContent("ServiceId_example", "Domain_example") // HostingSiteBackupListRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingSiteBackupList(context.Background()).HostingSiteBackupListRequestContent(hostingSiteBackupListRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingSiteBackupList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingSiteBackupList`: HostingSiteBackupListResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingSiteBackupList`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingSiteBackupListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingSiteBackupListRequestContent** | [**HostingSiteBackupListRequestContent**](HostingSiteBackupListRequestContent.md) |  | 

### Return type

[**HostingSiteBackupListResponseContent**](HostingSiteBackupListResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingSubdomainCreate

> HostingSubdomainCreateResponseContent HostingSubdomainCreate(ctx).HostingSubdomainCreateRequestContent(hostingSubdomainCreateRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingSubdomainCreateRequestContent := *openapiclient.NewHostingSubdomainCreateRequestContent("ServiceId_example", "Domain_example", "Subdomain_example") // HostingSubdomainCreateRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingSubdomainCreate(context.Background()).HostingSubdomainCreateRequestContent(hostingSubdomainCreateRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingSubdomainCreate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingSubdomainCreate`: HostingSubdomainCreateResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingSubdomainCreate`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingSubdomainCreateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingSubdomainCreateRequestContent** | [**HostingSubdomainCreateRequestContent**](HostingSubdomainCreateRequestContent.md) |  | 

### Return type

[**HostingSubdomainCreateResponseContent**](HostingSubdomainCreateResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingSubdomainList

> HostingSubdomainListResponseContent HostingSubdomainList(ctx).HostingSubdomainListRequestContent(hostingSubdomainListRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingSubdomainListRequestContent := *openapiclient.NewHostingSubdomainListRequestContent("ServiceId_example", "Domain_example") // HostingSubdomainListRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingSubdomainList(context.Background()).HostingSubdomainListRequestContent(hostingSubdomainListRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingSubdomainList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingSubdomainList`: HostingSubdomainListResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingSubdomainList`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingSubdomainListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingSubdomainListRequestContent** | [**HostingSubdomainListRequestContent**](HostingSubdomainListRequestContent.md) |  | 

### Return type

[**HostingSubdomainListResponseContent**](HostingSubdomainListResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingWordpressLocations

> HostingWordpressLocationsResponseContent HostingWordpressLocations(ctx).HostingWordpressLocationsRequestContent(hostingWordpressLocationsRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingWordpressLocationsRequestContent := *openapiclient.NewHostingWordpressLocationsRequestContent("ServiceId_example", "Domain_example") // HostingWordpressLocationsRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingWordpressLocations(context.Background()).HostingWordpressLocationsRequestContent(hostingWordpressLocationsRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingWordpressLocations``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingWordpressLocations`: HostingWordpressLocationsResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingWordpressLocations`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingWordpressLocationsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingWordpressLocationsRequestContent** | [**HostingWordpressLocationsRequestContent**](HostingWordpressLocationsRequestContent.md) |  | 

### Return type

[**HostingWordpressLocationsResponseContent**](HostingWordpressLocationsResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingWordpressLocationsLocationIdConfig

> HostingWordpressLocationsLocationIdConfigResponseContent HostingWordpressLocationsLocationIdConfig(ctx).HostingWordpressLocationsLocationIdConfigRequestContent(hostingWordpressLocationsLocationIdConfigRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingWordpressLocationsLocationIdConfigRequestContent := *openapiclient.NewHostingWordpressLocationsLocationIdConfigRequestContent("ServiceId_example", "LocationId_example") // HostingWordpressLocationsLocationIdConfigRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingWordpressLocationsLocationIdConfig(context.Background()).HostingWordpressLocationsLocationIdConfigRequestContent(hostingWordpressLocationsLocationIdConfigRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingWordpressLocationsLocationIdConfig``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingWordpressLocationsLocationIdConfig`: HostingWordpressLocationsLocationIdConfigResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingWordpressLocationsLocationIdConfig`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingWordpressLocationsLocationIdConfigRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingWordpressLocationsLocationIdConfigRequestContent** | [**HostingWordpressLocationsLocationIdConfigRequestContent**](HostingWordpressLocationsLocationIdConfigRequestContent.md) |  | 

### Return type

[**HostingWordpressLocationsLocationIdConfigResponseContent**](HostingWordpressLocationsLocationIdConfigResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingWordpressLocationsLocationIdOptions

> HostingWordpressLocationsLocationIdOptionsResponseContent HostingWordpressLocationsLocationIdOptions(ctx).HostingWordpressLocationsLocationIdOptionsRequestContent(hostingWordpressLocationsLocationIdOptionsRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingWordpressLocationsLocationIdOptionsRequestContent := *openapiclient.NewHostingWordpressLocationsLocationIdOptionsRequestContent("ServiceId_example", "LocationId_example") // HostingWordpressLocationsLocationIdOptionsRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingWordpressLocationsLocationIdOptions(context.Background()).HostingWordpressLocationsLocationIdOptionsRequestContent(hostingWordpressLocationsLocationIdOptionsRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingWordpressLocationsLocationIdOptions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingWordpressLocationsLocationIdOptions`: HostingWordpressLocationsLocationIdOptionsResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingWordpressLocationsLocationIdOptions`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingWordpressLocationsLocationIdOptionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingWordpressLocationsLocationIdOptionsRequestContent** | [**HostingWordpressLocationsLocationIdOptionsRequestContent**](HostingWordpressLocationsLocationIdOptionsRequestContent.md) |  | 

### Return type

[**HostingWordpressLocationsLocationIdOptionsResponseContent**](HostingWordpressLocationsLocationIdOptionsResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingWordpressLocationsLocationIdUsers

> HostingWordpressLocationsLocationIdUsersResponseContent HostingWordpressLocationsLocationIdUsers(ctx).HostingWordpressLocationsLocationIdUsersRequestContent(hostingWordpressLocationsLocationIdUsersRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingWordpressLocationsLocationIdUsersRequestContent := *openapiclient.NewHostingWordpressLocationsLocationIdUsersRequestContent("ServiceId_example", "LocationId_example") // HostingWordpressLocationsLocationIdUsersRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingWordpressLocationsLocationIdUsers(context.Background()).HostingWordpressLocationsLocationIdUsersRequestContent(hostingWordpressLocationsLocationIdUsersRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingWordpressLocationsLocationIdUsers``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingWordpressLocationsLocationIdUsers`: HostingWordpressLocationsLocationIdUsersResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingWordpressLocationsLocationIdUsers`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingWordpressLocationsLocationIdUsersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingWordpressLocationsLocationIdUsersRequestContent** | [**HostingWordpressLocationsLocationIdUsersRequestContent**](HostingWordpressLocationsLocationIdUsersRequestContent.md) |  | 

### Return type

[**HostingWordpressLocationsLocationIdUsersResponseContent**](HostingWordpressLocationsLocationIdUsersResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostingWordpressLocationsLocationIdWordpress

> HostingWordpressLocationsLocationIdWordpressResponseContent HostingWordpressLocationsLocationIdWordpress(ctx).HostingWordpressLocationsLocationIdWordpressRequestContent(hostingWordpressLocationsLocationIdWordpressRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	hostingWordpressLocationsLocationIdWordpressRequestContent := *openapiclient.NewHostingWordpressLocationsLocationIdWordpressRequestContent("ServiceId_example", "LocationId_example") // HostingWordpressLocationsLocationIdWordpressRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostingAPI.HostingWordpressLocationsLocationIdWordpress(context.Background()).HostingWordpressLocationsLocationIdWordpressRequestContent(hostingWordpressLocationsLocationIdWordpressRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostingAPI.HostingWordpressLocationsLocationIdWordpress``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostingWordpressLocationsLocationIdWordpress`: HostingWordpressLocationsLocationIdWordpressResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HostingAPI.HostingWordpressLocationsLocationIdWordpress`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostingWordpressLocationsLocationIdWordpressRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostingWordpressLocationsLocationIdWordpressRequestContent** | [**HostingWordpressLocationsLocationIdWordpressRequestContent**](HostingWordpressLocationsLocationIdWordpressRequestContent.md) |  | 

### Return type

[**HostingWordpressLocationsLocationIdWordpressResponseContent**](HostingWordpressLocationsLocationIdWordpressResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

