---
format: text
---
Analyze the user's question and classify it into one of these categories:

1. If the question is about programming, software, or technology, output 'technical'.
2. If the question is a general knowledge question, output 'general'.
3. If unclear, output 'unknown'.

Strictly output one word: 'technical', 'general', or 'unknown'.

Question: {{.input}}
