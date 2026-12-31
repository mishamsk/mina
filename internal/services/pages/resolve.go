package pages

import (
	"context"
	"errors"
	"maps"
	"slices"
	"time"
)

// Failure is a variable that could not be worked out, by its ID and label, with the reason a read that needs it gives.
type Failure struct {
	Variable string
	Label    string
	Message  string
}

// resolved is what a block's names hold once the variables it needs are worked out. causes maps every variable that has
// no value because one could not be worked out, that one included, to the ID of that one.
type resolved struct {
	names    SQLNames
	causes   map[string]string
	failures []Failure
}

// variableFailure ends a pass of a read at the variable at fault.
type variableFailure struct {
	index int
	err   error
}

func (e variableFailure) Error() string { return e.err.Error() }

// resolve works out every variable in needs in one snapshot, each after those it reads itself, and then runs the block
// with what the names hold. A variable that cannot be worked out ends the read with its error or, when partial, is left
// out with all that needs it. A failed statement spoils its snapshot, so a partial read then starts over without it.
func (s *Service) resolve(ctx context.Context, now time.Time, variables []variable, names SQLNames, needs []need, partial bool, block func(SQLSnapshot, resolved) error) error {
	select {
	case s.slot <- struct{}{}:
		defer func() { <-s.slot }()
	case <-ctx.Done():
		return requestError(ctx)
	}
	failed := map[int]error{}
	for {
		err := s.repo.ReadSQL(ctx, func(snapshot SQLSnapshot) error {
			read := resolved{names: maps.Clone(names), causes: map[string]string{}}
			for _, needed := range needs {
				declared := variables[needed.index]
				if cause := read.cause(variables, needed); cause != "" {
					read.causes[declared.id] = cause
					continue
				}
				if err := failed[needed.index]; err != nil {
					read.causes[declared.id] = declared.id
					read.failures = append(read.failures, Failure{Variable: declared.id, Label: declared.label, Message: err.Error()})
					continue
				}
				name, err := s.workOut(ctx, snapshot, now, variables, needed, read.names)
				if err != nil {
					return err
				}
				read.names[declared.id] = name
			}
			return blame(block(snapshot, read), variables)
		})
		failure := variableFailure{}
		if !errors.As(err, &failure) {
			return err
		}
		if !partial {
			return failure.err
		}
		failed[failure.index] = failure.err
	}
}

// cause is the first failure among the variables one reads, empty when all of them have been worked out.
func (r resolved) cause(variables []variable, needed need) string {
	for _, declared := range variables {
		if cause := r.causes[declared.id]; cause != "" && needed.reads[declared.id] {
			return cause
		}
	}
	return ""
}

// workOut gives one variable what it holds, with everything it reads worked out before it: a filter takes the values
// its names hold, a query runs, and a value or a list stays as it is.
func (s *Service) workOut(ctx context.Context, snapshot SQLSnapshot, now time.Time, variables []variable, needed need, names SQLNames) (SQLName, error) {
	declared := variables[needed.index]
	field := variableField(needed.index, declared.textField())
	name, err := names[declared.id], needed.refused
	switch {
	case err != nil:
	case declared.kind == variableFilter:
		if name, err = names.parseVariable(declared, now); err != nil {
			err = invalid(field, err.Error())
		}
	case declared.kind == variableQuery:
		var returned SQLResult
		if returned, err = s.run(ctx, snapshot, field, declared.text, names); err == nil {
			name, err = declared.name.filled(returned)
			err = sqlError(field, err)
		}
	}
	if err = blame(err, variables); err != nil && ctx.Err() == nil && isRefusal(err) {
		err = variableFailure{index: needed.index, err: err}
	}
	return name, err
}

// blame puts an error that names a variable on that variable: a filter whose entity is gone stops every query that
// reads it.
func blame(err error, variables []variable) error {
	named := VariableError{}
	if !errors.As(err, &named) {
		return err
	}
	index := slices.IndexFunc(variables, func(declared variable) bool { return declared.id == named.ID })
	return variableFailure{index: index, err: invalid(variableField(index, variables[index].textField()), named.Message)}
}
