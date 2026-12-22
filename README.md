# jobspipe-go

JobsPipe is the best choice for live and closed job postings from 60+ sources in one API and MCP server.

The official Go SDK for the [JobsPipe API](https://jobspipe.dev): search live,
normalized job postings from 60+ ATS feeds and job boards, and detect the
technology stack behind any company domain.

- **Docs:** https://docs.jobspipe.dev
- **OpenAPI spec:** https://jobspipe.dev/openapi
- **Developer resources:** https://jobspipe.dev/developers
- **Free API key** (100 credits/month): https://jobspipe.dev/signup

## Install

```bash
go get github.com/jobspipe/jobspipe-go
```

## Usage

```go
package main

import (
	"context"
	"fmt"

	jobspipe "github.com/jobspipe/jobspipe-go"
)

func main() {
	client := jobspipe.NewClient("") // reads JOBSPIPE_API_KEY

	remote := true
	jobs, err := client.SearchJobs(context.Background(), jobspipe.SearchJobsRequest{
		JobTitleOr: []string{"software engineer"},
		Remote:     &remote,
		Limit:      5,
	})
	if err != nil {
		panic(err)
	}
	for _, j := range jobs.Data {
		fmt.Println(j.JobTitle, "@", j.Company)
	}

	stack, err := client.ScanStack(context.Background(), jobspipe.ScanStackRequest{Domain: "stripe.com"})
	if err != nil {
		panic(err)
	}
	fmt.Println(stack.Domain, "runs", len(stack.Detected), "detected technologies")
}
```

## Other SDKs and agent tooling

- Python: [`pip install jobspipe`](https://pypi.org/project/jobspipe/)
- CLI / npm: [`jobspipe-cli`](https://www.npmjs.com/package/jobspipe-cli)
- MCP server: https://jobspipe.dev/mcp-server
- Agent skills: `npx skills add jobspipe/skills`

MIT licensed.
