package util

const (
	LabelSourceName = "source-name"
	// LabelDiskDataVolume true for data volume,false or empty for system volume
	LabelDiskDataVolume = "disk/data_volume"

	LabelVmStatus      = "vm/status"
	LabelImageUsedByVm = "image/used"
)

func SourceNameLabels(name string) map[string]string {
	return map[string]string{
		LabelSourceName: name,
	}
}

// VolumeActionLabels when clone/snapshot/restore volume, add source-name and disk/data_volume labels
func VolumeActionLabels(sourceName string, sourceLabel map[string]string) map[string]string {
	labels := SourceNameLabels(sourceName)
	if sourceLabel != nil {
		if v, ok := sourceLabel[LabelDiskDataVolume]; ok {
			labels[LabelDiskDataVolume] = v
		}
	}
	return labels
}
