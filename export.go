package intent

import (
	"encoding/json"
	"errors"
)

// Export always trains from the public synthetic examples. There is no code
// path to export a personalized model, a private catalog or a user prompt.
func Export(revision uint32) ([]byte, Manifest, error) {
	if revision < FirstRevision {
		return nil, Manifest{}, errors.New("revision predates the current intent format")
	}
	m := fit(trainingExamples())
	data, err := json.Marshal(artifact{Format, revision, kinds[:], m.params})
	if err != nil {
		return nil, Manifest{}, err
	}
	if _, _, err = Decode(data); err != nil {
		return nil, Manifest{}, err
	}
	return data, Manifest{Format, revision, Digest(data)}, nil
}

// Scores returns independent raw classifier outputs. Suggest adds catalog
// evidence, negative cues and abstention before offering any candidate.
func (m *Model) Scores(text string) map[Kind]float64 {
	p := m.predict(append(terms(normalize(text)), ""))
	return map[Kind]float64{Skill: p[0], App: p[1], Memory: p[2]}
}
