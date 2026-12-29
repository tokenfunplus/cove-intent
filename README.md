# Cove Intent

Cove Intent routes requests offline in English, Chinese, Japanese, Korean,
Spanish, French, Italian, Arabic and Russian. It scores three
independent intents (skill, app, memory), then checks the local catalog for
evidence. It can suggest more than one action or stay quiet. The package never
opens apps, reads chat history, saves memories or sends a draft over the network.

## Try it

Use Go 1.26 or later. The module uses only the standard library.

```sh
go run ./cmd/cove-intent -model release/v2/model.json 'Transcribe this voice memo'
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

`examples.go` contains 69 authored seeds. `training.go` expands
templates from `multilingual_training.go` and the original bilingual data,
deduplicates normalized text and shuffles 10,824 examples with a fixed PCG
seed. Keep test paraphrases and negatives separate from training examples.
No user logs, app databases or provider credentials are needed.

The feature extractor lowercases Unicode text, splits Han and other scripts,
takes overlapping Han bigrams and whole words elsewhere, keeps each term once
and appends a bias. Three independent logistic heads learn for 24 passes with
an initial learning rate of 0.35 on L2-normalized binary features. The public
trainer tapers the rate over the final eight passes. Corrections retain
their original update schedule.

```sh
go run ./cmd/cove-intent -revision 2 -out dist
go test -v -run 'Test(RoutingEvaluation|Holdout|Paraphrases|ReleaseSet|AdditionalRoutingScenarios|Multilingual.*|PublishedModel)$' .
```

The CLI writes a model and manifest. Tests compare the published artifact with
a fresh fit within floating-point tolerance. Last digits can differ by CPU.
Use the exact published bytes when verifying downloads. For a new release,
increment the revision, regenerate into `release/v2`, run the tests, and review
both files together. Keep the tokenizer, label order and scoring contract stable
within a format. A breaking change requires a new format and compatible client.

Revision 2 has 4,060 rows including bias and 12,180 float64 weights. The serialized
JSON is 291,740 bytes. The empty key is the bias. Each row is ordered as
`skill`, `app`, `memory`. The `cove-intent-v2` format requires the multilingual
router. Keep the original `release/manifest.json` and `release/model.json`
at revision 1 for older clients. New clients read revision 1 installations
offline and fetch updates from `release/v2/` on request. A rollback to an
older client requires reinstalling the original model.

## What the tests measure

The revision 2 inline router returned the expected target sets in 266 of 266
English and Chinese scenarios, with zero suggestions on 122 ordinary chats.
The nine-language suite separately checks 99 requests in both ranking modes
and 27 negative examples in both modes.
These are regression fixtures with a fixed synthetic catalog. They exercise
the classifier, catalog matching and suppression rules together. They do not
estimate field accuracy, measure raw classifier accuracy or guarantee coverage
of new languages or applications. Unfamiliar phrasing and ambiguous requests
may give poor matches. Always let the user choose whether to act.

Adapted from the [Cove](https://github.com/tokenfunplus/cove) local intent
router. Distributed under the [MIT license](LICENSE).
