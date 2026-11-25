package mapreduce

import (
	"encoding/json"
	"io"
	"os"
	"sort"
)

// doReduce does the job of a reduce worker: it reads the intermediate
// key/value pairs (produced by the map phase) for this task, sorts the
// intermediate key/value pairs by key, calls the user-defined reduce function
// (reduceF) for each key, and writes the output to disk.
func doReduce(
	jobName string, // the name of the whole MapReduce job
	reduceTaskNumber int, // which reduce task this is
	nMap int, // the number of map tasks that were run ("M" in the paper)
	reduceF func(key string, values []string) string,
) {
	groups := make(map[string][]string)

	for m := 0; m < nMap; m++ {
		f, err := os.Open(reduceName(jobName, m, reduceTaskNumber))
		checkError(err)

		dec := json.NewDecoder(f)
		for {
			var kv KeyValue
			if err := dec.Decode(&kv); err != nil {
				if err == io.EOF {
					break
				}
				checkError(err)
			}
			groups[kv.Key] = append(groups[kv.Key], kv.Value)
		}
		checkError(f.Close())
	}

	keys := make([]string, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	mergeFile, err := os.Create(mergeName(jobName, reduceTaskNumber))
	checkError(err)

	enc := json.NewEncoder(mergeFile)
	for _, k := range keys {
		err := enc.Encode(KeyValue{Key: k, Value: reduceF(k, groups[k])})
		checkError(err)
	}
	checkError(mergeFile.Close())
}
