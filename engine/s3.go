package engine

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"datacenter/app"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type s3Engine struct {
	name   string
	ds     app.DataSource
	client *s3.Client
	info   map[string]any
}

func newS3(name string, ds app.DataSource) (*s3Engine, error) {
	endpoint := ds.Host
	scheme := "http"
	if ds.TLSEnabled() {
		scheme = "https"
	}
	if ds.Port > 0 && !strings.Contains(endpoint, "://") {
		endpoint = fmt.Sprintf("%s://%s:%d", scheme, ds.Host, ds.Port)
	} else if ds.TLSEnabled() && strings.HasPrefix(endpoint, "http://") {
		endpoint = "https://" + strings.TrimPrefix(endpoint, "http://")
	}
	region := ds.Region
	if region == "" {
		region = "us-east-1"
	}
	tlsCfg, err := ds.BuildTLSConfig()
	if err != nil {
		return nil, err
	}
	opts := s3.Options{
		Region:       region,
		BaseEndpoint: aws.String(endpoint),
		Credentials:  credentials.NewStaticCredentialsProvider(ds.User, ds.Password, ""),
		UsePathStyle: true,
	}
	if tlsCfg != nil {
		opts.HTTPClient = &http.Client{Transport: &http.Transport{TLSClientConfig: tlsCfg}}
	}
	client := s3.New(opts)
	_ = name
	return &s3Engine{name: name, ds: ds, client: client, info: ds.MaskedInfo()}, nil
}

func (e *s3Engine) Name() string         { return e.name }
func (e *s3Engine) Type() string         { return e.ds.Type }
func (e *s3Engine) Info() map[string]any { return e.info }
func (e *s3Engine) Close() error         { return nil }

func (e *s3Engine) Health(ctx context.Context) error {
	_, err := e.client.ListBuckets(ctx, &s3.ListBucketsInput{})
	return err
}

func (e *s3Engine) Browse(ctx context.Context, path BrowsePath) (*BrowseResult, error) {
	if path.Bucket == "" {
		out, err := e.client.ListBuckets(ctx, &s3.ListBucketsInput{})
		if err != nil {
			return nil, err
		}
		nodes := make([]BrowseNode, 0, len(out.Buckets))
		for _, b := range out.Buckets {
			name := aws.ToString(b.Name)
			nodes = append(nodes, BrowseNode{ID: name, Name: name, Kind: "bucket", Leaf: false})
		}
		return &BrowseResult{Nodes: nodes}, nil
	}
	in := &s3.ListObjectsV2Input{
		Bucket: aws.String(path.Bucket),
		Prefix: aws.String(path.Prefix),
	}
	out, err := e.client.ListObjectsV2(ctx, in)
	if err != nil {
		return nil, err
	}
	nodes := make([]BrowseNode, 0, len(out.Contents))
	for _, obj := range out.Contents {
		key := aws.ToString(obj.Key)
		nodes = append(nodes, BrowseNode{
			ID: path.Bucket + "/" + key, Name: key, Kind: "object", Leaf: true,
			Meta: map[string]any{"size": aws.ToInt64(obj.Size)},
		})
	}
	return &BrowseResult{Nodes: nodes}, nil
}

func (e *s3Engine) Query(ctx context.Context, req QueryRequest) (*QueryResult, error) {
	if req.Bucket == "" || req.Key == "" {
		return nil, fmt.Errorf("bucket and key required")
	}
	out, err := e.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(req.Bucket),
		Key:    aws.String(req.Key),
	})
	if err != nil {
		return nil, err
	}
	defer out.Body.Close()
	data, err := io.ReadAll(io.LimitReader(out.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	return &QueryResult{
		Columns: []string{"bucket", "key", "content_type", "body"},
		Rows:    [][]any{{req.Bucket, req.Key, aws.ToString(out.ContentType), string(data)}},
	}, nil
}

func (e *s3Engine) Mutate(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	if req.Bucket == "" || req.Key == "" {
		return nil, fmt.Errorf("bucket and key required")
	}
	switch strings.ToLower(req.Op) {
	case "put", "insert", "update":
		ct := req.ContentType
		if ct == "" {
			ct = "application/octet-stream"
		}
		_, err := e.client.PutObject(ctx, &s3.PutObjectInput{
			Bucket:      aws.String(req.Bucket),
			Key:         aws.String(req.Key),
			Body:        bytes.NewReader([]byte(req.Body)),
			ContentType: aws.String(ct),
		})
		if err != nil {
			return nil, err
		}
		return &MutateResult{Affected: 1, Message: "put"}, nil
	case "delete":
		_, err := e.client.DeleteObject(ctx, &s3.DeleteObjectInput{
			Bucket: aws.String(req.Bucket),
			Key:    aws.String(req.Key),
		})
		if err != nil {
			return nil, err
		}
		return &MutateResult{Affected: 1, Message: "deleted"}, nil
	default:
		return nil, fmt.Errorf("unsupported op: %s", req.Op)
	}
}
