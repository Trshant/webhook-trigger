package word2vec

// Vocab holds the word-to-index mapping and frequency counts for a Word2Vec model.
type Vocab struct {
	Words     []string       // index → word
	Index     map[string]int // word → index
	Frequency map[string]int // word → count
}

// NewVocab creates an empty vocabulary.
func NewVocab() *Vocab {
	return &Vocab{
		Words:     nil,
		Index:     make(map[string]int),
		Frequency: make(map[string]int),
	}
}

// Size returns the number of words in the vocabulary.
func (v *Vocab) Size() int {
	return len(v.Words)
}

// Contains checks if a word is in the vocabulary.
func (v *Vocab) Contains(word string) bool {
	_, ok := v.Index[word]
	return ok
}
