package word2vec

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Model holds the Word2Vec model: vocabulary and input weight matrix.
type Model struct {
	Vocab *Vocab
	SynIn [][]float32 // Input weight matrix (vocab_size × vector_size)
}

// VocabSize returns the number of words in the vocabulary.
func (m *Model) VocabSize() int {
	return len(m.Vocab.Words)
}

// VectorSize returns the dimensionality of the word vectors.
func (m *Model) VectorSize() int {
	if len(m.SynIn) == 0 {
		return 0
	}
	return len(m.SynIn[0])
}

// NewUntrainedModel creates an empty model with the given vocabulary.
func NewUntrainedModel(vocab *Vocab) *Model {
	return &Model{
		Vocab: vocab,
	}
}

// SaveModel saves the model in a Go-native binary format plus a portable word2vec text file.
func (m *Model) SaveModel(dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// Save binary format
	if err := m.saveBinary(filepath.Join(dir, "model.bin")); err != nil {
		return fmt.Errorf("saving binary: %w", err)
	}

	// Save word2vec text format for portability
	if err := m.SaveWord2VecText(filepath.Join(dir, "vectors.txt")); err != nil {
		return fmt.Errorf("saving vectors.txt: %w", err)
	}

	// Save vocab frequencies
	if err := m.saveVocabFreq(filepath.Join(dir, "vocab_freq.json")); err != nil {
		return fmt.Errorf("saving vocab_freq: %w", err)
	}

	return nil
}

// LoadModel loads a model from binary format.
func LoadModel(dir string) (*Model, error) {
	return loadBinary(filepath.Join(dir, "model.bin"))
}

// LoadWord2VecText imports vectors from standard word2vec text format.
// This is used for one-time migration from Python-exported models.
func LoadWord2VecText(path string) (*Model, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024) // 1MB line buffer

	// First line: vocabSize vectorSize
	if !scanner.Scan() {
		return nil, fmt.Errorf("empty file")
	}
	header := strings.Fields(scanner.Text())
	if len(header) != 2 {
		return nil, fmt.Errorf("invalid header: %q", scanner.Text())
	}
	vocabSize, err := strconv.Atoi(header[0])
	if err != nil {
		return nil, fmt.Errorf("invalid vocab size: %w", err)
	}
	vecSize, err := strconv.Atoi(header[1])
	if err != nil {
		return nil, fmt.Errorf("invalid vector size: %w", err)
	}

	vocab := NewVocab()
	synIn := make([][]float32, 0, vocabSize)

	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) != vecSize+1 {
			continue // skip malformed lines
		}
		word := fields[0]
		vec := make([]float32, vecSize)
		for i := 0; i < vecSize; i++ {
			v, err := strconv.ParseFloat(fields[i+1], 32)
			if err != nil {
				return nil, fmt.Errorf("parsing vector for %q: %w", word, err)
			}
			vec[i] = float32(v)
		}

		vocab.Index[word] = len(vocab.Words)
		vocab.Words = append(vocab.Words, word)
		vocab.Frequency[word] = 1 // Default frequency; will be overridden by vocab_freq.json if available
		synIn = append(synIn, vec)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	m := &Model{
		Vocab: vocab,
		SynIn: synIn,
	}

	return m, nil
}

// LoadWord2VecTextWithFreq loads vectors from text format and vocab frequencies from JSON.
func LoadWord2VecTextWithFreq(vectorsPath, freqPath string) (*Model, error) {
	m, err := LoadWord2VecText(vectorsPath)
	if err != nil {
		return nil, err
	}

	// Load frequency file if it exists
	data, err := os.ReadFile(freqPath)
	if err != nil {
		if os.IsNotExist(err) {
			return m, nil // No freq file, use defaults
		}
		return nil, err
	}

	var freq map[string]int
	if err := json.Unmarshal(data, &freq); err != nil {
		return nil, fmt.Errorf("parsing vocab_freq.json: %w", err)
	}

	for word, count := range freq {
		if _, ok := m.Vocab.Index[word]; ok {
			m.Vocab.Frequency[word] = count
		}
	}

	return m, nil
}

// SaveWord2VecText saves vectors in standard word2vec text format.
func (m *Model) SaveWord2VecText(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := bufio.NewWriter(f)
	fmt.Fprintf(w, "%d %d\n", m.Vocab.Size(), m.VectorSize())

	for i, word := range m.Vocab.Words {
		fmt.Fprintf(w, "%s", word)
		for j := 0; j < m.VectorSize(); j++ {
			fmt.Fprintf(w, " %g", m.SynIn[i][j])
		}
		fmt.Fprintln(w)
	}

	return w.Flush()
}

func (m *Model) saveVocabFreq(path string) error {
	data, err := json.Marshal(m.Vocab.Frequency)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// BinaryModelMeta represents model metadata for the binary format.
type BinaryModelMeta struct {
	Version int
	VocabSz int
	HeadOff uint64
}

func (m *BinaryModelMeta) serialize(buf *[]byte) {
	*buf = binary.BigEndian.AppendUint32(*buf, uint32(m.Version))
	*buf = binary.BigEndian.AppendUint32(*buf, uint32(m.VocabSz))
	*buf = binary.BigEndian.AppendUint32(*buf, uint32(int32(m.HeadOff)))
}

// LoadModelMeta loads metadata from a binary model file.
func loadModelMeta(r io.Reader) (*BinaryModelMeta, error) {
	buf := make([]byte, 12)
	if _, err := io.ReadFull(r, buf); err != nil {
		return nil, err
	}
	return &BinaryModelMeta{
		Version: int(binary.BigEndian.Uint32(buf)),
		VocabSz: int(binary.BigEndian.Uint32(buf[4:])),
	}, nil
}

func (m *Model) saveBinary(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	meta := &BinaryModelMeta{Version: 2, VocabSz: m.Vocab.Size()}

	// Serialize metadata
	ver := meta.Version
	_ = ver
	binary.Write(f, binary.BigEndian, uint32(meta.Version))
	binary.Write(f, binary.BigEndian, uint32(len(m.Vocab.Words)))

	// Write vocab
	for _, word := range m.Vocab.Words {
		binary.Write(f, binary.BigEndian, uint16(len(word)))
		f.Write([]byte(word))
	}

	// Write SynIn vectors
	for _, row := range m.SynIn {
		binary.Write(f, binary.BigEndian, row)
	}

	return f.Close()
}

func loadBinary(path string) (*Model, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var ver uint32
	if err := binary.Read(f, binary.BigEndian, &ver); err != nil {
		return nil, err
	}

	var vocabSz uint32
	if err := binary.Read(f, binary.BigEndian, &vocabSz); err != nil {
		return nil, err
	}
	
	vocab := NewVocab()
	vocab.Words = make([]string, 0, vocabSz)
	
	for i := uint32(0); i < vocabSz; i++ {
		var wordLen uint16
		if err := binary.Read(f, binary.BigEndian, &wordLen); err != nil {
			return nil, err
		}
		word := make([]byte, wordLen)
		if _, err := io.ReadFull(f, word); err != nil {
			return nil, err
		}
		vocab.Words = append(vocab.Words, string(word))
		vocab.Index[string(word)] = int(i)
		vocab.Frequency[string(word)] = int(binary.BigEndian.Uint32(make([]byte, 4)))
	}

	var synInSz int
	if err := binary.Read(f, binary.BigEndian, &synInSz); err != nil {
		return nil, err
	}

	synIn := make([][]float32, vocabSz)
	for i := uint32(0); i < vocabSz; i++ {
		vec := make([]float32, int(synInSz))
		if err := binary.Read(f, binary.BigEndian, &vec); err != nil {
			return nil, err
		}
		synIn[int(i)] = vec
	}

	return &Model{
		Vocab: vocab,
		SynIn: synIn,
	}, nil
}
