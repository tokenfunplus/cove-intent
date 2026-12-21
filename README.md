# Cove Intent

Cove Intent is a small offline router for English and Chinese. It scores three
independent intents (skill, app, memory), then checks the local catalog for
evidence. It can suggest more than one action or stay quiet. The package never
opens apps, reads chat history, saves memories or sends a draft over the network.

## Try it

Use Go 1.26 or later. The module uses only the standard library.

```sh
go run ./cmd/cove-intent -model release/model.json 'Transcribe this voice memo'
go test -race ./...
```

The CLI prints the raw label scores. Use the Go API to filter those scores
against available capabilities before offering an action.

```go
import intent "github.com/tokenfunplus/cove-intent"

func suggestions(prompt string) []intent.Match {
    catalog := []intent.Candidate{{
        Kind: intent.App, ID: "my-observatory", Name: "Star Atlas",
        SuggestFor: []string{"Plot an asteroid trajectory"},
    }}
    return intent.Bundled().Suggest(prompt, catalog)
}
```

Use `intent.Decode(data)` for a compatible external release after checking its
SHA-256 against the expected manifest. It returns a model, revision and error.
Apply local labels with `model.WithCorrections(examples)` on a per-scope basis.
Keep corrections on the device. Only the public generator can export weights.

## Train and evaluate

`examples.go` contains 69 authored seeds. `training.go` expands bilingual
templates for requests, refusals and ordinary chat, deduplicates normalized text
and shuffles 3,982 examples with a fixed PCG seed. To improve coverage, add
synthetic examples there and add separate test paraphrases and negatives.
No user logs, app databases or provider credentials are needed.

The feature extractor lowercases Unicode text, splits Han and other scripts,
takes overlapping Han bigrams and whole words elsewhere, keeps each term once
and appends a bias. Three independent logistic heads learn for 24 passes with
a learning rate of 0.35 on L2-normalized binary features.

```sh
go run ./cmd/cove-intent -revision 1 -out dist
go test -v -run 'Test(RoutingEvaluation|Holdout|Paraphrases|ReleaseSet|AdditionalRoutingScenarios|PublishedModel)$' .
```

The CLI writes a model and manifest. Tests compare the published artifact with
a fresh fit within floating-point tolerance. Last digits can differ by CPU.
Use the exact published bytes when verifying downloads. For a new release,
increment the revision, regenerate into `release`, run the tests, and review
both files together. Keep the tokenizer, label order and scoring contract stable
within a format. A breaking change requires a new format and compatible client.

Revision 1 has 2,204 rows including bias and 6,612 float64 weights. The serialized
JSON is 156,387 bytes. The empty key is the bias. Each row is ordered as
`skill`, `app`, `memory`. The file is data only.

## What the tests measure

The revision 1 inline router returned the expected target sets in 266 of 266
handwritten scenarios, with zero suggestions on 122 ordinary-chat cases.
These are regression fixtures with a fixed synthetic catalog. They exercise
the classifier, catalog matching and suppression rules together. They do not
estimate field accuracy, measure raw classifier accuracy or guarantee coverage
of new languages or applications. Unfamiliar phrasing and ambiguous requests
may give poor matches. Always let the user choose whether to act.

Adapted from the [Cove](https://github.com/tokenfunplus/cove) local intent
router. Distributed under the [MIT license](LICENSE).
