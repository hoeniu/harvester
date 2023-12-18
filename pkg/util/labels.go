package util

const (
	LabelSourceName = "source-name"
)

func SourceNameLabels(name string) map[string]string {
	return map[string]string{
		LabelSourceName: name,
	}
}
