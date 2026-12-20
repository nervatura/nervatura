package mcp

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	cu "github.com/nervatura/component/pkg/util"
	"github.com/nervatura/nervatura/v6/pkg/api"
	md "github.com/nervatura/nervatura/v6/pkg/model"
	td "github.com/nervatura/nervatura/v6/test/driver"
)

func Test_modelDelete(t *testing.T) {
	tests := []struct {
		name      string // description of this test case
		inputData map[string]any
		wantErr   bool
		confirm   *mcp.ElicitResult
		ds        *api.DataStore
	}{
		{
			name: "success",
			inputData: map[string]any{
				"code": "CUS123456",
			},
			wantErr: false,
			confirm: &mcp.ElicitResult{
				Action: "accept", Content: map[string]any{"confirm": "YES"},
			},
			ds: &api.DataStore{
				Db: &td.TestDriver{
					Config: cu.IM{
						"Query": func(queries []md.Query) ([]cu.IM, error) {
							return []cu.IM{{"id": 1, "code": "CUS123456"}}, nil
						},
						"Update": func(data md.Update) (int64, error) {
							return 1, nil
						},
					},
				},
			},
		},
		{
			name: "decline",
			inputData: map[string]any{
				"code": "CUS123456",
			},
			wantErr: false,
			confirm: &mcp.ElicitResult{Action: "decline"},
		},
		{
			name: "code not found",
			inputData: map[string]any{
				"code": "XXX123456",
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.WithValue(context.Background(), md.DataStoreCtxKey, tt.ds)
			req := &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{
				Name: "nervatura_customer_delete",
			}}
			if tt.confirm != nil {
				req.Params.InputResponses = mcp.InputResponseMap{"confirm": tt.confirm}
			}
			_, _, gotErr := modelDelete(ctx, req, tt.inputData)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("modelDelete() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("modelDelete() succeeded unexpectedly")
			}
		})
	}
}

func Test_extendDelete(t *testing.T) {
	tests := []struct {
		name      string // description of this test case
		inputData map[string]any
		wantErr   bool
		response  mcp.InputResponse
		ds        *api.DataStore
		toolName  string
	}{
		{
			name: "success",
			inputData: map[string]any{
				"code": "CUS123456",
			},
			wantErr: false,
			response: &mcp.ElicitResult{
				Action: "accept", Content: map[string]any{"confirm": "YES"},
			},
			toolName: "nervatura_contact_delete",
			ds: &api.DataStore{
				Db: &td.TestDriver{
					Config: cu.IM{
						"Query": func(queries []md.Query) ([]cu.IM, error) {
							return []cu.IM{{"id": 1, "code": "CUS123456", "contacts": []cu.IM{{"id": 1, "surname": "Doe"}}}}, nil
						},
						"Update": func(data md.Update) (int64, error) {
							return 1, nil
						},
					},
				},
			},
		},
		{
			name: "decline",
			inputData: map[string]any{
				"code": "CUS123456",
			},
			wantErr:  false,
			response: &mcp.ElicitResult{Action: "decline"},
			toolName: "nervatura_contact_delete",
			ds: &api.DataStore{
				Db: &td.TestDriver{
					Config: cu.IM{
						"Query": func(queries []md.Query) ([]cu.IM, error) {
							return []cu.IM{{"id": 1, "code": "CUS123456", "contacts": []cu.IM{{"id": 1, "surname": "Doe"}}}}, nil
						},
						"Update": func(data md.Update) (int64, error) {
							return 1, nil
						},
					},
				},
			},
		},
		{
			name: "invalid confirmation response",
			inputData: map[string]any{
				"code": "CUS123456",
			},
			wantErr:  true,
			response: &mcp.ListRootsResult{},
			toolName: "nervatura_contact_delete",
			ds: &api.DataStore{
				Db: &td.TestDriver{
					Config: cu.IM{
						"Query": func(queries []md.Query) ([]cu.IM, error) {
							return []cu.IM{{"id": 1, "code": "CUS123456", "contacts": []cu.IM{{"id": 1, "surname": "Doe"}}}}, nil
						},
					},
				},
			},
		},
		{
			name: "index out of range",
			inputData: map[string]any{
				"code":  "CUS123456",
				"index": 1,
			},
			wantErr:  true,
			toolName: "nervatura_contact_delete",
			ds: &api.DataStore{
				Db: &td.TestDriver{
					Config: cu.IM{
						"Query": func(queries []md.Query) ([]cu.IM, error) {
							return []cu.IM{{"id": 1, "code": "CUS123456", "contacts": []cu.IM{{"id": 1, "surname": "Doe"}}}}, nil
						},
						"Update": func(data md.Update) (int64, error) {
							return 1, nil
						},
					},
				},
			},
		},
		{
			name: "not found",
			inputData: map[string]any{
				"code":  "CUS123456",
				"index": 1,
			},
			wantErr:  true,
			toolName: "nervatura_contact_delete",
			ds: &api.DataStore{
				Db: &td.TestDriver{
					Config: cu.IM{
						"Query": func(queries []md.Query) ([]cu.IM, error) {
							return []cu.IM{}, nil
						},
						"Update": func(data md.Update) (int64, error) {
							return 1, nil
						},
					},
				},
			},
		},
		{
			name: "invalid code",
			inputData: map[string]any{
				"code":  "XXX123456",
				"index": 1,
			},
			wantErr:  true,
			toolName: "nervatura_contact_delete",
			ds: &api.DataStore{
				Db: &td.TestDriver{
					Config: cu.IM{
						"Query": func(queries []md.Query) ([]cu.IM, error) {
							return []cu.IM{}, nil
						},
						"Update": func(data md.Update) (int64, error) {
							return 1, nil
						},
					},
				},
			},
		},
		{
			name: "invalid tool",
			inputData: map[string]any{
				"code":  "XXX123456",
				"index": 1,
			},
			wantErr:  true,
			toolName: "nervatura_customer_delete",
			ds: &api.DataStore{
				Db: &td.TestDriver{
					Config: cu.IM{
						"Query": func(queries []md.Query) ([]cu.IM, error) {
							return []cu.IM{}, nil
						},
						"Update": func(data md.Update) (int64, error) {
							return 1, nil
						},
					},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.WithValue(context.Background(), md.DataStoreCtxKey, tt.ds)
			req := &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Name: tt.toolName}}
			if tt.response != nil {
				req.Params.InputResponses = mcp.InputResponseMap{"confirm": tt.response}
			}
			_, _, gotErr := extendDelete(ctx, req, tt.inputData)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("extendDelete() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("extendDelete() succeeded unexpectedly")
			}
		})
	}
}

func Test_deleteConfirmation(t *testing.T) {
	t.Run("requests confirmation", func(t *testing.T) {
		result, confirmed, err := deleteConfirmation(&mcp.CallToolRequest{
			Params: &mcp.CallToolParamsRaw{},
		})
		if err != nil {
			t.Fatalf("deleteConfirmation() failed: %v", err)
		}
		if confirmed {
			t.Fatal("deleteConfirmation() confirmed unexpectedly")
		}
		if _, ok := result.InputRequests["confirm"].(*mcp.ElicitParams); !ok {
			t.Fatalf("deleteConfirmation() input request = %T", result.InputRequests["confirm"])
		}
	})

	t.Run("rejects invalid response", func(t *testing.T) {
		_, _, err := deleteConfirmation(&mcp.CallToolRequest{
			Params: &mcp.CallToolParamsRaw{
				InputResponses: mcp.InputResponseMap{"confirm": &mcp.ListRootsResult{}},
			},
		})
		if err == nil {
			t.Fatal("deleteConfirmation() succeeded unexpectedly")
		}
	})
}

func Test_modelDeleteMultiRoundTrip(t *testing.T) {
	for _, protocolVersion := range []string{"2026-07-28", "2025-11-25"} {
		t.Run(protocolVersion, func(t *testing.T) {
			ctx := context.Background()
			ds := &api.DataStore{
				Db: &td.TestDriver{Config: cu.IM{
					"Query": func(queries []md.Query) ([]cu.IM, error) {
						return []cu.IM{{"id": 1, "code": "CUS1731101982N123"}}, nil
					},
					"Update": func(data md.Update) (int64, error) {
						return 1, nil
					},
				}},
			}

			server := mcp.NewServer(&mcp.Implementation{Name: "delete-server", Version: "v1.0.0"}, nil)
			mcp.AddTool(server, &mcp.Tool{Name: "delete_customer"}, func(ctx context.Context, req *mcp.CallToolRequest, input map[string]any) (*mcp.CallToolResult, any, error) {
				return modelDelete(context.WithValue(ctx, md.DataStoreCtxKey, ds), req, input)
			})
			clientTransport, serverTransport := mcp.NewInMemoryTransports()
			serverSession, err := server.Connect(ctx, serverTransport, nil)
			if err != nil {
				t.Fatalf("server.Connect() failed: %v", err)
			}
			defer serverSession.Close()

			client := mcp.NewClient(&mcp.Implementation{Name: "delete-client", Version: "v1.0.0"}, &mcp.ClientOptions{
				ElicitationHandler: func(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
					return &mcp.ElicitResult{
						Action: "accept",
						Content: map[string]any{
							"confirm": "YES",
						},
					}, nil
				},
			})
			clientSession, err := client.Connect(ctx, clientTransport, &mcp.ClientSessionOptions{
				ProtocolVersion: protocolVersion,
			})
			if err != nil {
				t.Fatalf("client.Connect() failed: %v", err)
			}
			defer clientSession.Close()

			result, err := clientSession.CallTool(ctx, &mcp.CallToolParams{
				Name:      "delete_customer",
				Arguments: map[string]any{"code": "CUS1731101982N123"},
			})
			if err != nil {
				t.Fatalf("CallTool() failed: %v", err)
			}
			if result.IsError || !cu.ToBoolean(cu.ToIM(result.StructuredContent, cu.IM{})["success"], false) {
				t.Fatalf("CallTool() result = %#v", result)
			}
		})
	}
}
