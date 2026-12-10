package opsutils

import (
	"github.com/moby/buildkit/solver/pb"
	"github.com/pkg/errors"
)

func Validate(op *pb.Op) error {
	if op == nil {
		return errors.New("invalid nil op")
	}

	inputCount := len(op.Inputs)
	switch op := op.Op.(type) {
	case *pb.Op_Source:
		if op.Source == nil {
			return errors.New("invalid nil source op")
		}
		if inputCount != 0 {
			return errors.Errorf("invalid source op with %d inputs", inputCount)
		}
	case *pb.Op_Exec:
		if op.Exec == nil {
			return errors.New("invalid nil exec op")
		}
		if op.Exec.Meta == nil {
			return errors.New("invalid exec op with no meta")
		}
		if len(op.Exec.Meta.Args) == 0 {
			return errors.New("invalid exec op with no args")
		}
		if len(op.Exec.Mounts) == 0 {
			return errors.New("invalid exec op with no mounts")
		}

		isRoot := false
		for _, m := range op.Exec.Mounts {
			if m.Dest == pb.RootMount {
				isRoot = true
			}
			if m.Input < 0 && m.Input != int64(pb.Empty) {
				return errors.Errorf("invalid exec op mount input index %d", m.Input)
			}
		}
		if !isRoot {
			return errors.New("invalid exec op with no rootfs")
		}
	case *pb.Op_File:
		if op.File == nil {
			return errors.New("invalid nil file op")
		}
		if len(op.File.Actions) == 0 {
			return errors.New("invalid file op with no actions")
		}
	case *pb.Op_Build:
		if op.Build == nil {
			return errors.New("invalid nil build op")
		}
		for k, inp := range op.Build.Inputs {
			if inp == nil {
				return errors.Errorf("invalid build op with nil input %q", k)
			}
		}
	case *pb.Op_Merge:
		if op.Merge == nil {
			return errors.New("invalid nil merge op")
		}
		if len(op.Merge.Inputs) != inputCount {
			return errors.Errorf("invalid merge op with %d inner inputs and %d outer inputs", len(op.Merge.Inputs), inputCount)
		}
	case *pb.Op_Diff:
		if op.Diff == nil {
			return errors.New("invalid nil diff op")
		}
		if op.Diff.Lower == nil || op.Diff.Upper == nil {
			return errors.New("invalid diff op with nil lower or upper input")
		}
		var diffInputCount int
		if op.Diff.Lower.Input != int64(pb.Empty) {
			diffInputCount++
		}
		if op.Diff.Upper.Input != int64(pb.Empty) {
			diffInputCount++
		}
		if diffInputCount != inputCount {
			return errors.Errorf("invalid diff op with %d inner inputs and %d outer inputs", diffInputCount, inputCount)
		}
	case *pb.Op_Passthrough:
		if op.Passthrough == nil {
			return errors.New("invalid nil passthrough op")
		}
		if op.Passthrough.Id == "" {
			return errors.New("invalid passthrough op with no id")
		}
		if len(op.Passthrough.Outputs) == 0 {
			return errors.New("invalid passthrough op with no outputs")
		}
		for _, input := range op.Passthrough.Outputs {
			if input < 0 || inputCount > 0 && input >= int64(inputCount) {
				return errors.Errorf("invalid passthrough output input index %d", input)
			}
		}
	}
	return nil
}
