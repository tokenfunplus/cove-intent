---
license: mit
language:
- en
- zh
pipeline_tag: text-classification
tags:
- intent-classification
- multi-label-classification
- logistic-regression
- on-device
- go
---

# Cove Intent

An offline, multi-label intent classifier for English and Chinese. It scores
requests for skills, installed apps and relevant saved memories. It does not
generate replies or perform actions. A host supplies its own catalog and asks
the user to review suggested actions.

## Use

Download `model.json` and `manifest.json` together. Verify the digest before
loading. Use the [Go implementation and training code](https://github.com/tokenfunplus/cove-intent)
with Go 1.26 or later. In the source checkout, run the following command
with the downloaded model path.

```sh
go run ./cmd/cove-intent -model /path/to/model.json 'Extract the text from this photo'
```

This is a custom data-only JSON format. It uses whole words and overlapping
Han bigrams, with a bias and three independent logistic classifiers. Each row
holds weights in skill, app, memory order. The empty key is the bias. Revision
1 includes 2,204 rows and 6,612 weights in 156,387 serialized bytes.

## Training and limitations

Training uses 3,982 synthetic examples from authored seeds and templates,
with 24 passes over normalized binary features. No personal corrections or
user conversations are included. New apps provide their own capability cues.

On 266 handwritten regression scenarios the complete inline router matched all
expected target sets, including 122 ordinary chat cases with no suggestions.
This tests a fixed catalog plus routing rules and does not measure raw model
accuracy or predict real-world performance. Ambiguous prompts and unfamiliar
vocabulary may be missed. Never use a score as permission to share or execute.
