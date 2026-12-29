---
license: mit
language:
- en
- zh
- ja
- ko
- es
- fr
- it
- ar
- ru
pipeline_tag: text-classification
tags:
- intent-classification
- multi-label-classification
- logistic-regression
- on-device
- go
---

# Cove Intent

Cove Intent recognizes requests in English, Chinese, Japanese, Korean,
Spanish, French, Italian, Arabic and Russian. It scores requests for skills,
installed apps and relevant saved memories offline. It does not
generate replies or perform actions. A host supplies its own catalog and asks
the user to review suggested actions.

## Use

Download `v2/model.json` and `v2/manifest.json` together. Verify the digest before
loading. Use the [Go implementation and training code](https://github.com/tokenfunplus/cove-intent)
with Go 1.26 or later. In the source checkout, run the following command
with the downloaded model path.

```sh
go run ./cmd/cove-intent -model /path/to/model.json 'Extract the text from this photo'
```

This is a custom data-only JSON format. It uses whole words and overlapping
Han bigrams, with a bias and three independent logistic classifiers. Each row
holds weights in skill, app, memory order. The empty key is the bias. Revision
2 includes 4,060 rows and 12,180 weights in 291,740 serialized bytes.

Revision 2 uses `cove-intent-v2`. Its matching Go package supplies the
localized capability phrases, memory topics and refusal checks. The root
files remain at revision 1 for clients with the original router.

## Training and limitations

Training uses 10,824 synthetic examples from authored seeds and templates,
with 24 passes over normalized binary features. No personal corrections or
user conversations are included. New apps provide their own capability cues.

The inline router matched all 266 English and Chinese regression scenarios,
including 122 ordinary chats. A separate nine-language suite checks 99
requests and 27 discussions, refusals and quoted translations in both modes.
This tests a fixed catalog plus routing rules and does not measure raw model
accuracy or predict real-world performance. Ambiguous prompts and unfamiliar
vocabulary may be missed. Never use a score as permission to share or execute.
