# hakcsp
Return domains in CSP headers in http response. This might be used to uncover more domains that are affiliated with a target.

The tool reads every `Content-Security-Policy` and `Content-Security-Policy-Report-Only` response header, plus `Content-Security-Policy` HTML meta tags, and prints the hostnames found in those policies.

# Installation

```
go get github.com/hakluke/hakcsp
```

# Usage

Pipe URLs into the tool. You can use `-t` to set the number of goroutines, and `-timeout` to set the per-request timeout in seconds.

```
echo urls | hakcsp -t 8 -timeout 10
```
