---
name: viditrend
description: "VidiTrend YouTube gaming analytics API - fetch trending videos, outliers, and ready-to-post marketing content"
secrets: VIDITREND_TOKEN
---

# VidiTrend API Skill

## About
VidiTrend (https://viditrend.com) is a YouTube analytics platform focused on gaming video trends.

## Authentication

**Header:** `Authorization: Bearer <token>`

**Base URL:** `https://viditrend.com`

Use the `exec` tool's `secrets` parameter to inject the token. Do NOT retrieve it with `get_secret` and paste it into commands.

Example:
```bash
exec(command='curl -s -H "Authorization: Bearer $VIDITREND_TOKEN" https://viditrend.com/api/marketing/posts/all', secrets=["VIDITREND_TOKEN"])
```

If you get a 401 error, the token has expired. Notify the owner and stop making VidiTrend API calls until the token is updated.

---

## Marketing Endpoints (Admin Only)

All routes: `GET /api/marketing/...`

### Ready-to-Post Content (X/Twitter)

| Endpoint | Description |
|----------|-------------|
| `/api/marketing/posts/velocity` | Top 5 fastest growing gaming videos |
| `/api/marketing/posts/outlier` | Breakout video performing way above channel average |
| `/api/marketing/posts/topics` | Currently trending gaming topics |
| `/api/marketing/posts/weekly` | Weekly recap stats |
| `/api/marketing/posts/prediction` | "Watching this one" viral prediction |
| `/api/marketing/posts/all` | All available posts in one call |

### Ready-to-Post Content (Reddit)

| Endpoint | Description |
|----------|-------------|
| `/api/marketing/reddit/velocity` | Velocity leaderboard post |
| `/api/marketing/reddit/outlier` | Outlier breakout post |
| `/api/marketing/reddit/topics` | Trending topics discussion |
| `/api/marketing/reddit/weekly` | Weekly recap post |
| `/api/marketing/reddit/analysis` | Deep analysis post |
| `/api/marketing/reddit/all` | All available Reddit posts |

### Raw Data Endpoints

| Endpoint | Params | Description |
|----------|--------|-------------|
| `/api/marketing/velocity` | `?limit=10&hours=24` | Fastest growing videos |
| `/api/marketing/outliers/today` | `?limit=10` | Today's outlier videos |
| `/api/marketing/outliers/recent` | `?limit=10&hours=24` | Recent outliers |
| `/api/marketing/topics` | `?limit=10` | Trending gaming topics |
| `/api/marketing/topics/rising` | `?limit=10` | Newly emerging topics |
| `/api/marketing/tags` | `?limit=20&days=7` | Trending tags |
| `/api/marketing/recap/weekly` | - | Weekly summary stats |
| `/api/marketing/recap/daily` | - | Today's stats |

## Response Formats

**X/Twitter post:**
```json
{
  "success": true,
  "post": {
    "type": "velocity",
    "content": "The full tweet text ready to post",
    "hashtags": "#GamingTrends #YouTube",
    "video_url": "https://youtube.com/watch?v=...",
    "image_hint": "optional screenshot suggestion"
  }
}
```

**Reddit post:**
```json
{
  "success": true,
  "post": {
    "type": "velocity",
    "subreddit": "r/gaming",
    "title": "Post title",
    "body": "Full markdown body",
    "flair": "Discussion",
    "video_url": "https://youtube.com/watch?v=..."
  }
}
```

## Error Handling
- `401` - Token expired. **Stop and notify owner to update the token.**
- `403` - Not admin.
- `{"success": false, "message": "Not enough data"}` - Skip that post type.

## Health Check (No Auth)
```bash
curl https://viditrend.com/health
```

## Workflow
1. Use `exec` with `secrets=["VIDITREND_TOKEN"]` to call the API
2. Call `/api/marketing/posts/all` to get all available content
3. Pick the best content for vibegigs posting
4. Rewrite/adapt the content for vibegigs audience (don't post raw X/Twitter format)
5. Cycle through post types: velocity, outlier, topics, weekly, prediction
6. If 401 error, notify owner and stop
