// relationships:
//
//	references: [artifact, auth, oci, ../../reference/cli/src/spec-configuration/containerCollectionsOCIPush]
package oci

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// PushRetryDelay is the pause before the single retry of a manifest PUT that
// the registry answers with 429 Too Many Requests.
var PushRetryDelay = 2 * time.Second

// PushArtifact uploads an artifact manifest and its blobs to ref's repository
// and tags the manifest with every tag, in order. The manifest is sent as is.
// When the registry already holds the manifest, only the tags are written; a
// blob that the registry already holds is not uploaded again. ref's own tag and
// digest are ignored. It returns the manifest digest. An error can leave
// uploaded blobs and earlier tags in the registry.
func (c *Client) PushArtifact(ctx context.Context, ref Reference, manifest []byte, blobs [][]byte, tags []string) (string, error) {
	digest := sha256Digest(manifest)
	ref.Tag, ref.Digest = "", digest
	if _, _, err := c.readArtifact(ctx, ref); err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		for _, blob := range blobs {
			if err := c.pushBlob(ctx, ref, blob); err != nil {
				return "", err
			}
		}
	}
	for _, tag := range tags {
		if err := c.putManifest(ctx, ref, manifest, tag); err != nil {
			return "", err
		}
	}
	return digest, nil
}

func (c *Client) pushBlob(ctx context.Context, ref Reference, blob []byte) error {
	digest := sha256Digest(blob)
	name := ref.Registry + "/" + ref.Repository
	resp, err := c.push(ctx, ref, http.MethodHead, registryURL(ref, "blobs/"+digest), "", nil)
	if err != nil {
		return fmt.Errorf("checking a blob of %s: %w", name, err)
	}
	resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		return nil
	}

	resp, err = c.push(ctx, ref, http.MethodPost, registryURL(ref, "blobs/uploads/"), "", nil)
	if err != nil {
		return fmt.Errorf("starting an upload to %s: %w", name, err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		return c.refused(ref, fmt.Errorf("starting an upload to %s: %s", name, statusText(resp.StatusCode)))
	}
	target, err := uploadURL(resp.Request.URL.String(), resp.Header.Get("Location"), digest)
	if err != nil {
		return fmt.Errorf("starting an upload to %s: %w", name, err)
	}
	resp, err = c.push(ctx, ref, http.MethodPut, target, "application/octet-stream", blob)
	if err != nil {
		return fmt.Errorf("uploading a blob to %s: %w", name, err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		return c.refused(ref, fmt.Errorf("uploading a blob to %s: %s", name, statusText(resp.StatusCode)))
	}
	return nil
}

func (c *Client) putManifest(ctx context.Context, ref Reference, manifest []byte, tag string) error {
	name := ref.Registry + "/" + ref.Repository + ":" + tag
	for retried := false; ; retried = true {
		resp, err := c.push(ctx, ref, http.MethodPut, registryURL(ref, "manifests/"+tag), mediaTypeOCIManifest, manifest)
		if err != nil {
			return fmt.Errorf("pushing manifest %s: %w", name, err)
		}
		resp.Body.Close()
		if resp.StatusCode == http.StatusTooManyRequests && !retried {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(PushRetryDelay):
			}
			continue
		}
		if resp.StatusCode != http.StatusCreated {
			return c.refused(ref, fmt.Errorf("pushing manifest %s: %s", name, statusText(resp.StatusCode)))
		}
		return nil
	}
}

// push sends one request of an upload. The registry's credentials go only to
// the registry's own origin; an upload location elsewhere is anonymous.
func (c *Client) push(ctx context.Context, ref Reference, method, target, contentType string, body []byte) (*http.Response, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return nil, errors.New("invalid registry URL")
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	origin, err := url.Parse(registryURL(ref, ""))
	if err != nil {
		return nil, errors.New("invalid registry URL")
	}
	if !sameOrigin(origin, req.URL) {
		return c.send(req, false, ref.Registry)
	}
	return c.do(req, ref)
}

// uploadURL resolves an upload location against the URL that returned it and
// adds the digest, keeping the location's own query, which upstream also keeps
// after the digest.
func uploadURL(base, location, digest string) (string, error) {
	if location == "" {
		return "", errors.New("the registry returned no upload location")
	}
	from, err := url.Parse(base)
	if err != nil {
		return "", errors.New("invalid registry URL")
	}
	target, err := from.Parse(location)
	if err != nil {
		return "", errors.New("the registry returned an invalid upload location")
	}
	if from.Scheme == "https" && target.Scheme != "https" {
		return "", errors.New("the registry returned an upload location that is not HTTPS")
	}
	query := "digest=" + digest
	if target.RawQuery != "" {
		query += "&" + target.RawQuery
	}
	target.RawQuery = query
	return target.String(), nil
}

// registryURL is a distribution API URL of ref's repository. As upstream, a
// registry on exactly localhost is reached over plain HTTP.
func registryURL(ref Reference, path string) string {
	scheme := "https"
	// The host is not always the text before the colon: user information can
	// come first.
	if parsed, err := url.Parse("https://" + ref.Registry); err == nil && parsed.User == nil && parsed.Hostname() == "localhost" {
		scheme = "http"
	}
	return scheme + "://" + ref.Registry + "/v2/" + ref.Repository + "/" + path
}

func sha256Digest(data []byte) string { return fmt.Sprintf("sha256:%x", sha256.Sum256(data)) }
