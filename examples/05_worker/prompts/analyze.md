---
format: json
schema:
  reply:
    type: object
    required: [topic, key_points, sentiment]
    properties:
      topic: {type: string}
      key_points:
        type: array
        items: {type: string}
      sentiment: {type: string}
---
Analyze the following text and extract:
- The main topic
- Key points (as a list)
- Overall sentiment (positive, negative, or neutral)

Text: {{.input}}
