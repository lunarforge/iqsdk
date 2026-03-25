---
format: text
---
Write a brief report based on this analysis:

Topic: {{.steps.analysis.topic}}
Sentiment: {{.steps.analysis.sentiment}}
Key Points:
{{range .steps.analysis.key_points}}- {{.}}
{{end}}

Format the report with a title, summary paragraph, and bullet points.
