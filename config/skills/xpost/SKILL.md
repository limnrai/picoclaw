---
name: xpost
description: "Post tweets to X (Twitter) using API v2"
secrets: x_api_key, x_api_secret, x_access_token, x_access_token_secret
---

# X (Twitter) Posting Skill — API v2

Post tweets to X using OAuth 1.0a authentication.

## Authentication

X API v2 requires OAuth 1.0a signature for posting. Use the `exec` tool's `secrets` parameter to inject credentials as environment variables. Do NOT use `get_secret` to retrieve them.

Required secrets:
- `x_api_key` — API Key (Consumer Key)
- `x_api_secret` — API Secret (Consumer Secret)
- `x_access_token` — Access Token
- `x_access_token_secret` — Access Token Secret

### Generating the OAuth 1.0a Authorization Header

Because OAuth 1.0a requires HMAC-SHA1 signing of each request, you **cannot** use a simple Bearer token. Write the Python script below to `/tmp/xpost.py`, then invoke it via `exec` with secrets injected:

```bash
exec(command='python3 /tmp/xpost.py "$X_API_KEY" "$X_API_SECRET" "$X_ACCESS_TOKEN" "$X_ACCESS_TOKEN_SECRET" "$TWEET_TEXT"', secrets=["x_api_key", "x_api_secret", "x_access_token", "x_access_token_secret"])
```

Python script (`/tmp/xpost.py`):
```python
import json, sys, urllib.request, urllib.parse
from urllib.request import Request
import hmac, hashlib, base64, time, uuid

api_key = sys.argv[1]
api_secret = sys.argv[2]
access_token = sys.argv[3]
access_token_secret = sys.argv[4]
tweet_text = sys.argv[5]

url = 'https://api.x.com/2/tweets'
method = 'POST'

oauth_params = {
    'oauth_consumer_key': api_key,
    'oauth_nonce': uuid.uuid4().hex,
    'oauth_signature_method': 'HMAC-SHA1',
    'oauth_timestamp': str(int(time.time())),
    'oauth_token': access_token,
    'oauth_version': '1.0'
}

params_str = '&'.join(f'{urllib.parse.quote(k, safe=""))}={urllib.parse.quote(v, safe="")}' for k, v in sorted(oauth_params.items()))
base_string = f'{method}&{urllib.parse.quote(url, safe="")}&{urllib.parse.quote(params_str, safe="")}'
signing_key = f'{urllib.parse.quote(api_secret, safe="")}&{urllib.parse.quote(access_token_secret, safe="")}'
signature = base64.b64encode(hmac.new(signing_key.encode(), base_string.encode(), hashlib.sha1).digest()).decode()

oauth_params['oauth_signature'] = signature
auth_header = 'OAuth ' + ', '.join(f'{k}="{urllib.parse.quote(v, safe="")}"' for k, v in sorted(oauth_params.items()))

body = json.dumps({'text': tweet_text}).encode()
req = Request(url, data=body, method='POST')
req.add_header('Authorization', auth_header)
req.add_header('Content-Type', 'application/json')

try:
    resp = urllib.request.urlopen(req)
    print(resp.read().decode())
except urllib.error.HTTPError as e:
    print(f'HTTP {e.code}: {e.read().decode()}', file=sys.stderr)
    sys.exit(1)
```

### Step-by-step usage

1. Write the tweet text (max 280 characters)
2. Write the Python script above to `/tmp/xpost.py`
3. Run via exec with secrets: `exec(command='python3 /tmp/xpost.py "$X_API_KEY" "$X_API_SECRET" "$X_ACCESS_TOKEN" "$X_ACCESS_TOKEN_SECRET" "Your tweet here"', secrets=["x_api_key", "x_api_secret", "x_access_token", "x_access_token_secret"])`

## API Endpoint

#### POST /2/tweets
Create a tweet.

URL: `https://api.x.com/2/tweets`

Request body:
```json
{
  "text": "Your tweet text here (max 280 characters)"
}
```

Success response:
```json
{
  "data": {
    "id": "1234567890",
    "text": "Your tweet text here"
  }
}
```

## Rate Limits

| Limit | Free Tier |
|-------|-----------|
| Tweets per month | 1,500 |
| Tweets per 24h | 50 |
| Requests per 15 min | 1 |

## Content Guidelines

- Maximum 280 characters per tweet
- Hashtags: use `#hashtag` format
- Mentions: use `@username` format
- Links are auto-shortened and count ~23 characters
- No duplicate tweets within a short period

## Error Responses

| Status | Meaning |
|--------|---------|
| 201 | Tweet created successfully |
| 401 | Authentication failed — check OAuth credentials |
| 403 | Forbidden — app permissions or account issue |
| 429 | Rate limited — wait and retry |

Common 403 causes:
- App doesn't have "Read and Write" permissions (default is Read-only)
- Free tier doesn't support the endpoint
- Account suspended or locked
