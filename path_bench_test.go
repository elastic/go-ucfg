// Licensed to Elasticsearch B.V. under one or more contributor
// license agreements. See the NOTICE file distributed with
// this work for additional information regarding copyright
// ownership. Elasticsearch B.V. licenses this file to you under
// the Apache License, Version 2.0 (the "License"); you may
// not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package ucfg

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mayBeNumber may only rule out strings that strconv.ParseInt rejects anyway.
func TestMayBeNumber(t *testing.T) {
	for _, s := range []string{
		"", "a", "name", "_1", "x1", ".1", "e5", "inf", "NaN",
		"0", "1", "42", "+5", "-3", "0x1f", "0X1F", "0b101", "0o17", "017", "1_000", "-0x10", "+0b1",
		"1a", "0xzz", "--1",
	} {
		_, err := strconv.ParseInt(s, 0, 64)
		if err == nil {
			assert.True(t, mayBeNumber(s), "mayBeNumber(%q) must be true when ParseInt accepts it", s)
		}
	}
	assert.False(t, mayBeNumber("name"), "a plain name is not a number")
	assert.False(t, mayBeNumber(""), "the empty string is not a number")
}

func TestParseFieldNumericKeys(t *testing.T) {
	assert.Equal(t, idxField{3}, parseField("3", 100, false), "plain index")
	assert.Equal(t, idxField{16}, parseField("0x10", 100, false), "hex index")
	assert.Equal(t, namedField{"3"}, parseField("3", 100, true), "numeric keys enabled keeps the name")
	assert.Equal(t, namedField{"1000"}, parseField("1000", 100, false), "index above maxIdx is a name")
	assert.Equal(t, namedField{"name"}, parseField("name", 100, false), "plain name")
}

func BenchmarkParseField(b *testing.B) {
	for _, in := range []string{"name", "timeout", "3"} {
		b.Run(in, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				parseField(in, 100, false)
			}
		})
	}
}

func BenchmarkParsePath(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		parsePath("output.elasticsearch.hosts", ".", 100, false, false)
	}
}

type allocTestInner struct {
	Enabled bool   `config:"enabled"`
	Name    string `config:"name"`
}

type allocTestConfig struct {
	ID      string                 `config:"id"`
	Timeout int                    `config:"timeout"`
	Tags    []string               `config:"tags"`
	Inner   allocTestInner         `config:"inner"`
	Extra   map[string]interface{} `config:",inline"`
	Ignored string                 `config:"-"`
}

func allocTestConfigData(t testing.TB) *Config {
	t.Helper()
	cfg, err := NewFrom(map[string]interface{}{
		"id":      "x",
		"timeout": 5,
		"tags":    []string{"a", "b"},
		"inner":   map[string]interface{}{"enabled": true, "name": "n"},
		"other":   "kept in the inline map",
	})
	require.NoError(t, err)
	return cfg
}

func BenchmarkUnpackStruct(b *testing.B) {
	cfg := allocTestConfigData(b)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		var out allocTestConfig
		if err := cfg.Unpack(&out); err != nil {
			b.Fatal(err)
		}
	}
}
