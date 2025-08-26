package onshape_test

import (
	"testing"

	"github.com/onshape-public/go-client/onshape"
)

func TestPartStudioAPI(t *testing.T) {
	InitializeTester[*onshape.PartStudioApiService](t)

	OpenAPITest{
		Call:   onshape.ApiGetPartStudioNamedViewsRequest{},
		Expect: Todo(),
	}.Execute()

	OpenAPITest{
		Call:   onshape.ApiCreatePartStudioRequest{},
		Expect: Todo(),
	}.Execute()

	OpenAPITest{
		Call:   onshape.ApiUpdatePartStudioFeatureRequest{},
		Expect: Todo(),
	}.Execute()

	OpenAPITest{
		Call:   onshape.ApiDeletePartStudioFeatureRequest{},
		Expect: Todo(),
	}.Execute()

	OpenAPITest{
		Call:   onshape.ApiUpdateRollbackRequest{},
		Expect: Todo(),
	}.Execute()

	OpenAPITest{
		Call:   onshape.ApiUpdateFeaturesRequest{},
		Expect: Todo(),
	}.Execute()

	OpenAPITest{
		Call:   onshape.ApiGetPartStudioBodyDetailsRequest{},
		Expect: Todo(),
	}.Execute()

	OpenAPITest{
		Call:   onshape.ApiGetPartStudioBoundingBoxesRequest{},
		Expect: Todo(),
	}.Execute()

	OpenAPITest{
		Call:   onshape.ApiComparePartStudiosRequest{},
		Expect: Todo(),
	}.Execute()

	OpenAPITest{
		Call:   onshape.ApiGetPartStudioFeaturesRequest{},
		Expect: Todo(),
	}.Execute()

	OpenAPITest{
		Call:   onshape.ApiAddPartStudioFeatureRequest{},
		Expect: Todo(),
	}.Execute()

	OpenAPITest{
		Call:   onshape.ApiEvalFeatureScriptRequest{},
		Expect: Todo(),
	}.Execute()

	OpenAPITest{
		Call:   onshape.ApiGetFeatureScriptRepresentationRequest{},
		Expect: Todo(),
	}.Execute()

	OpenAPITest{
		Call:   onshape.ApiGetPartStudioFeatureSpecsRequest{},
		Expect: Todo(),
	}.Execute()

	OpenAPITest{
		Call:   onshape.ApiGetFeatureScriptTableRequest{},
		Expect: Todo(),
	}.Execute()

	OpenAPITest{
		Call:   onshape.ApiExportPartStudioGltfRequest{},
		Expect: Todo(),
	}.Execute()

	OpenAPITest{
		Call:   onshape.ApiTranslateIdsRequest{},
		Expect: Todo(),
	}.Execute()

	OpenAPITest{
		Call:   onshape.ApiGetPartStudioMassPropertiesRequest{},
		Expect: Todo(),
	}.Execute()

	OpenAPITest{
		Call:   onshape.ApiExportParasolidRequest{},
		Expect: Todo(),
	}.Execute()

	OpenAPITest{
		Call:   onshape.ApiGetPartStudioShadedViewsRequest{},
		Expect: Todo(),
	}.Execute()

	OpenAPITest{
		Call:   onshape.ApiExportPartStudioStlRequest{},
		Expect: Todo(),
	}.Execute()

	OpenAPITest{
		Call:   onshape.ApiGetPartStudioEdgesRequest{},
		Expect: Todo(),
	}.Execute()

	OpenAPITest{
		Call:   onshape.ApiGetPartStudioFacesRequest{},
		Expect: Todo(),
	}.Execute()

	OpenAPITest{
		Call:   onshape.ApiCreatePartStudioTranslationRequest{},
		Expect: Todo(),
	}.Execute()

}

// TODO: test session needs to have a part
// func TestPartStudioAPI_stl_redirect(t *testing.T) {
// 	cfg := onshape.NewAPIConfiguration()
// 	cfg.Servers[0].URL = "https://creocollab.dev.onshape.com/api/v12"
// 	cfg.Debug = true
// 	var client *onshape.APIClient
// 	var err error
// 	ctx := context.Background()
// 	atlasEnterpriseID := os.Getenv(onshape.ContextEntID.String())
// 	accesstoken := os.Getenv(onshape.ContextAccessToken.String())
// 	if accesstoken != "" && atlasEnterpriseID != "" {
// 		cfg.HTTPClient = &http.Client{
// 			CheckRedirect: func(req *http.Request, via []*http.Request) error {
// 				if len(via) > 0 {
// 					if auth := via[0].Header.Get("Authorization"); auth != "" && req.Header.Get("Authorization") == "" {
// 						req.Header.Add("Authorization", auth)
// 					}
// 				}
// 				if cfg.Debug {
// 					dump, err := httputil.DumpRequestOut(req, true)
// 					if err != nil {
// 						return err
// 					}
// 					log.Printf("\n%s\n", string(dump))
// 				}

// 				return nil // Proceed with the redirect
// 			},
// 		}
// 		client = onshape.NewAPIClient(cfg)
// 		ctx = context.WithValue(ctx, onshape.ContextAccessToken, accesstoken)
// 		ctx = context.WithValue(ctx, onshape.ContextEntID, atlasEnterpriseID)
// 	} else {
// 		client, err = onshape.NewAPIClientFromEnv()
// 		require.NoError(t, err)
// 	}

// 	doc, _, err := client.DocumentApi.CreateDocument(ctx).BTDocumentParams(onshape.BTDocumentParams{
// 		Name:        &testhelper.DocumentName,
// 		Description: &testhelper.DocumentDescription,
// 		IsPublic:    Ptr(false),
// 	}).Execute()
// 	require.NoError(t, err)
// 	require.NotNil(t, doc)

// 	widPtr := doc.GetDefaultWorkspace().Id
// 	require.NotNil(t, widPtr)
// 	wid := *widPtr
// 	did := doc.GetId()

// 	elements, _, err := client.DocumentApi.GetElementsInDocument(ctx, did, "w", wid).Execute()
// 	require.NotNil(t, elements)
// 	require.NoError(t, err)

// 	var eid string
// 	for _, el := range elements {

// 		if el.ElementType != nil && string(*el.ElementType) == "PARTSTUDIO" {
// 			require.NotNil(t, el.Id)
// 			eid = *el.Id
// 			break
// 		}
// 	}

// 	require.NotEmpty(t, eid)

// 	req := client.PartStudioApi.ExportPartStudioStl(ctx, did, "w", *widPtr, eid)
// 	httpResp, err := client.PartStudioApi.ExportPartStudioStlExecute(req)
// 	require.NoError(t, err)
// 	require.NotNil(t, httpResp)
// }
