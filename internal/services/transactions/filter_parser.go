package transactions

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/values"
)

// ParseFilter parses one transaction filter expression without looking up the entities it names.
// Relative offsets use now's location for initiated and UTC for pending and posted.
// resolve says what a $(name) holds; without it a name is refused.
// Syntax and limit failures are invalid requests.
func ParseFilter(text string, now time.Time, resolve FilterParameterResolver) (FilterExpression, error) {
	for offset, character := range text {
		if character == utf8.RuneError && !strings.HasPrefix(text[offset:], string(utf8.RuneError)) {
			return nil, filterErrorf(offset, "must be valid UTF-8")
		}
	}
	tokens, err := lexFilterTokens(text)
	if err != nil {
		return nil, err
	}
	if countedFilterLength(text, tokens) > maxFilterLength {
		return nil, services.InvalidRequest(
			"filter syntax outside quoted reference values must be at most " + strconv.Itoa(maxFilterLength) + " characters")
	}
	if len(tokens) == 0 {
		return nil, filterErrorf(0, "must contain at least one term")
	}
	parser := &filterParser{tokens: tokens, now: now, resolve: resolve}
	expression, err := parser.parseOr(0)
	if err != nil {
		return nil, err
	}
	if token := parser.peek(); token.kind != filterTokenEnd {
		return nil, filterErrorf(token.offset, "unexpected %s", filterTokenDescription(token))
	}
	return expression, nil
}

type filterParser struct {
	tokens  []filterToken
	pos     int
	terms   int
	now     time.Time
	resolve FilterParameterResolver
}

func (p *filterParser) peek() filterToken {
	if p.pos < len(p.tokens) {
		return p.tokens[p.pos]
	}
	return filterToken{kind: filterTokenEnd, offset: p.endOffset()}
}

func (p *filterParser) endOffset() int {
	if len(p.tokens) == 0 {
		return 0
	}
	last := p.tokens[len(p.tokens)-1]
	return last.offset + len(last.text)
}

func (p *filterParser) next() filterToken {
	token := p.peek()
	p.pos++
	return token
}

func filterTokenDescription(token filterToken) string {
	switch token.kind {
	case filterTokenAnd:
		return "and"
	case filterTokenOr:
		return "or"
	case filterTokenRParen:
		return ")"
	case filterTokenEnd:
		return "end of expression"
	default:
		return strconv.Quote(token.text)
	}
}

func startsFilterUnary(token filterToken) bool {
	switch token.kind {
	case filterTokenTerm, filterTokenNot, filterTokenLParen:
		return true
	default:
		return false
	}
}

func (p *filterParser) parseOr(depth int) (FilterExpression, error) {
	terms := []FilterExpression{}
	for {
		term, err := p.parseAnd(depth)
		if err != nil {
			return nil, err
		}
		terms = append(terms, term)
		if p.peek().kind != filterTokenOr {
			break
		}
		p.next()
	}
	if len(terms) == 1 {
		return terms[0], nil
	}
	return &FilterOr{Terms: terms}, nil
}

func (p *filterParser) parseAnd(depth int) (FilterExpression, error) {
	terms := []FilterExpression{}
	for {
		term, err := p.parseUnary(depth)
		if err != nil {
			return nil, err
		}
		terms = append(terms, term)
		token := p.peek()
		if token.kind == filterTokenAnd {
			p.next()
			continue
		}
		if startsFilterUnary(token) {
			return nil, filterErrorf(token.offset, "expected and or or before %s", filterTokenDescription(token))
		}
		break
	}
	if len(terms) == 1 {
		return terms[0], nil
	}
	return &FilterAnd{Terms: terms}, nil
}

func (p *filterParser) parseUnary(depth int) (FilterExpression, error) {
	token := p.next()
	switch token.kind {
	case filterTokenNot:
		inner, err := p.parseUnary(depth)
		if err != nil {
			return nil, err
		}
		if doubleNegation, ok := inner.(*FilterNot); ok {
			return doubleNegation.Term, nil
		}
		return &FilterNot{Term: inner}, nil
	case filterTokenLParen:
		if depth >= maxFilterDepth {
			return nil, filterErrorf(token.offset, "must nest at most %d levels deep", maxFilterDepth)
		}
		inner, err := p.parseOr(depth + 1)
		if err != nil {
			return nil, err
		}
		if closing := p.next(); closing.kind != filterTokenRParen {
			return nil, filterErrorf(token.offset, "has an unclosed group starting here")
		}
		return inner, nil
	case filterTokenTerm:
		p.terms++
		if p.terms > maxFilterTerms {
			return nil, filterErrorf(token.offset, "must contain at most %d terms", maxFilterTerms)
		}
		return p.parseTermLeaf(token)
	case filterTokenEnd:
		return nil, filterErrorf(p.endOffset(), "expected a term")
	default:
		return nil, filterErrorf(token.offset, "unexpected %s", filterTokenDescription(token))
	}
}

func (p *filterParser) parseTermLeaf(token filterToken) (FilterExpression, error) {
	fieldText, operator, rawValue, valueOffsetInToken, err := splitFilterTerm(token.text)
	if err != nil {
		return nil, filterErrorf(token.offset, "%s", err.Error())
	}
	field := FilterField(fieldText)
	if strings.ContainsRune(rawValue, '"') && !filterValueIsQuoted(rawValue) && !filterValueStartsEntityIDLiteral(rawValue) {
		return nil, filterErrorf(token.offset, "quotes must delimit one complete value")
	}
	if strings.Contains(rawValue, ":") && !filterValueIsQuoted(rawValue) && !filterValueStartsEntityIDLiteral(rawValue) {
		return nil, filterErrorf(token.offset, "values containing : must be quoted")
	}
	valueOffset := token.offset + valueOffsetInToken
	switch {
	case membershipFilterFields[field]:
		if operator != ":" {
			return nil, filterErrorf(token.offset, "field %s only supports : membership terms", fieldText)
		}
		parameter, err := p.parseParameter(valueOffset, field, rawValue)
		if err != nil {
			return nil, err
		}
		if parameter != nil {
			return namedMembershipTerm(token.offset, field, parameter)
		}
		onlyIDs := field == FilterFieldTransaction || field == FilterFieldRecord
		if filterValueStartsEntityIDLiteral(rawValue) {
			if !onlyIDs && !namedFilterFields[field] {
				return nil, filterErrorf(valueOffset, "field %s does not accept entity-ID literals", fieldText)
			}
			entityID, err := parseFilterEntityIDLiteral(rawValue)
			if err != nil {
				return nil, filterErrorf(valueOffset, "entity-ID literal must use # followed by a positive base-10 integer")
			}
			if field == FilterFieldMember {
				return &FilterMemberTerm{MemberIDs: []int64{entityID}}, nil
			}
			return &FilterEntityTerm{Field: field, EntityID: entityID}, nil
		}
		if onlyIDs {
			return nil, filterErrorf(valueOffset, "field %s needs an ID literal such as #42", fieldText)
		}
		if namedFilterFields[field] && field != FilterFieldMember {
			return parseFilterEntityTermLeaf(token.offset, valueOffset, field, rawValue)
		}
		value, escapeOffset, err := decodeFilterValue(rawValue)
		if err != nil {
			return nil, filterErrorf(valueOffset+escapeOffset, "%s", err.Error())
		}
		return p.parseMembershipTermLeaf(token.offset, field, value)
	case comparisonFilterFields[field]:
		if operator == ":" {
			return nil, filterErrorf(token.offset, "field %s requires =, >, >=, <, or <= comparisons", fieldText)
		}
		parameter, err := p.parseParameter(valueOffset, field, rawValue)
		if err != nil {
			return nil, err
		}
		if parameter != nil {
			return namedComparison(token.offset, field, FilterCompareOp(operator), parameter)
		}
		if filterValueStartsEntityIDLiteral(rawValue) {
			return nil, filterErrorf(valueOffset, "field %s does not accept entity-ID literals", fieldText)
		}
		value, escapeOffset, err := decodeFilterValue(rawValue)
		if err != nil {
			return nil, filterErrorf(valueOffset+escapeOffset, "%s", err.Error())
		}
		return p.parseComparisonTermLeaf(token.offset, field, FilterCompareOp(operator), value)
	case field == FilterFieldMemo:
		if operator != ":" && operator != "=" {
			return nil, filterErrorf(token.offset, "field memo only supports : to search and = to match exactly")
		}
		parameter, err := p.parseParameter(valueOffset, field, rawValue)
		if err != nil {
			return nil, err
		}
		term := &FilterMemoTerm{Exact: operator == "=", Parameter: parameter}
		if parameter.Missing() {
			return term, nil
		}
		if parameter != nil {
			term.Text = parameter.Value.(string)
		} else {
			if filterValueStartsEntityIDLiteral(rawValue) {
				return nil, filterErrorf(valueOffset, "memo text starting with # must be quoted")
			}
			var escapeOffset int
			if term.Text, escapeOffset, err = decodeFilterValue(rawValue); err != nil {
				return nil, filterErrorf(valueOffset+escapeOffset, "%s", err.Error())
			}
		}
		if term.Text == "" {
			return nil, filterErrorf(valueOffset, "memo text must not be empty")
		}
		return term, nil
	default:
		return nil, filterErrorf(token.offset, "has unknown field %q", fieldText)
	}
}

var filterParameterPattern = regexp.MustCompile(`^\$\(([a-z][a-z0-9_]*(?:\.[a-z][a-z0-9_]*)?)\)$`)

// parseParameter reads a value written $(name), nil for any other value.
func (p *filterParser) parseParameter(offset int, field FilterField, rawValue string) (*FilterParameter, error) {
	if !strings.HasPrefix(rawValue, "$(") {
		return nil, nil
	}
	match := filterParameterPattern.FindStringSubmatch(rawValue)
	if match == nil {
		return nil, filterErrorf(offset, "needs $(name) alone as the whole value")
	}
	position, ok := filterParameterPositions[field]
	if !ok {
		return nil, filterErrorf(offset, "field %s takes no $(name)", field)
	}
	if p.resolve == nil {
		return nil, filterErrorf(offset, "cannot read %s; only a page's filter variables read names", rawValue)
	}
	parameter, err := p.resolve(match[1])
	if err != nil {
		return nil, filterErrorf(offset, "%s", err.Error())
	}
	if parameter.List && !position.lists || !slices.Contains(position.types, parameter.Type) {
		holds := string(parameter.Type)
		if parameter.List {
			holds += " list"
		}
		return nil, filterErrorf(offset, "field %s needs %s, and %s is of type %s", field, position.needs, rawValue, holds)
	}
	return &parameter, nil
}

// namedMembershipTerm puts each thing a name holds under the rules for a literal.
func namedMembershipTerm(offset int, field FilterField, parameter *FilterParameter) (FilterExpression, error) {
	switch field {
	case FilterFieldMember:
		names := parameter.Texts()
		for _, name := range names {
			if err := checkFilterMemberName(offset, name); err != nil {
				return nil, err
			}
		}
		return &FilterMemberTerm{Names: names, Parameter: parameter}, nil
	case FilterFieldTransaction, FilterFieldRecord:
		for _, id := range parameter.IDs() {
			if id <= 0 {
				return nil, filterErrorf(offset, "field %s needs positive IDs", field)
			}
		}
	default:
		for _, path := range parameter.Texts() {
			if err := checkFilterFQN(offset, path); err != nil {
				return nil, err
			}
		}
	}
	return &FilterEntityTerm{Field: field, Parameter: parameter}, nil
}

// namedComparison gives a term the value a name holds under the rules for a literal, or none when it is missing.
func namedComparison(offset int, field FilterField, op FilterCompareOp, parameter *FilterParameter) (FilterExpression, error) {
	date, _ := parameter.Value.(values.CivilDate)
	switch field {
	case FilterFieldAmount, FilterFieldAmountUSD:
		term := &FilterDecimalTerm{Field: field, Op: op, Parameter: parameter}
		if parameter.Missing() {
			return term, nil
		}
		var err error
		term.Value, err = filterAmount(offset, field, parameter.Value)
		return term, err
	case FilterFieldInitiated:
		return &FilterDateTerm{Op: op, Date: date, Parameter: parameter}, nil
	default:
		return &FilterTimestampTerm{Field: field, Op: op, Time: date.Time().UTC(), Parameter: parameter}, nil
	}
}

// filterAmount is an amount operand, from literal text or from what a name holds.
func filterAmount(offset int, field FilterField, operand any) (amount values.Decimal, err error) {
	switch operand := operand.(type) {
	case values.Decimal:
		amount = operand
	case int64:
		amount, err = values.DecimalFromInt64(operand)
	case string:
		amount, err = values.ParseNonNegativeDecimal(operand)
	}
	if err != nil || amount.Sign() < 0 {
		return amount, filterErrorf(offset, "field %s needs nonnegative decimals with at most 10 integer digits and 8 fractional digits", field)
	}
	return amount, nil
}

func checkFilterMemberName(offset int, name string) error {
	if name == "" {
		return filterErrorf(offset, "member value must be a member name")
	}
	return nil
}

func checkFilterFQN(offset int, fqn string) error {
	if err := services.ValidateFQN(fqn); err != nil {
		return filterErrorf(offset, "entity value %q must be a valid FQN", fqn)
	}
	return nil
}

func filterValueStartsEntityIDLiteral(rawValue string) bool {
	return !filterValueIsQuoted(rawValue) && strings.HasPrefix(rawValue, "#")
}

func parseFilterEntityIDLiteral(rawValue string) (int64, error) {
	digits := strings.TrimPrefix(rawValue, "#")
	if digits == "" || strings.ContainsFunc(digits, func(character rune) bool {
		return character < '0' || character > '9'
	}) {
		return 0, fmt.Errorf("malformed entity-ID literal")
	}
	entityID, err := strconv.ParseInt(digits, 10, 64)
	if err != nil || entityID <= 0 {
		return 0, fmt.Errorf("malformed entity-ID literal")
	}
	return entityID, nil
}

// splitFilterTerm separates one raw term into its field, operator, and raw value.
func splitFilterTerm(text string) (string, string, string, int, error) {
	inQuotes := false
	for index := 0; index < len(text); index++ {
		character := text[index]
		if character == '"' {
			inQuotes = !inQuotes
			continue
		}
		if inQuotes {
			if character == '\\' {
				index++
			}
			continue
		}
		switch character {
		case ':':
			return splitFilterTermParts(text, index, index+1, ":")
		case '>', '<':
			if index+1 < len(text) && text[index+1] == '=' {
				return splitFilterTermParts(text, index, index+2, string(character)+"=")
			}
			return splitFilterTermParts(text, index, index+1, string(character))
		case '=':
			return splitFilterTermParts(text, index, index+1, "=")
		}
	}
	return "", "", "", 0, fmt.Errorf("term %q needs a field:value, field=value, field>value, field>=value, field<value, or field<=value form", text)
}

func splitFilterTermParts(text string, operatorOffset int, valueStart int, operator string) (string, string, string, int, error) {
	field := strings.TrimSpace(text[:operatorOffset])
	rawValue := text[valueStart:]
	trimmedValue := strings.TrimLeft(rawValue, " \t\n\r")
	valueOffset := valueStart + len(rawValue) - len(trimmedValue)
	return field, operator, strings.TrimSpace(trimmedValue), valueOffset, nil
}

func filterValueIsQuoted(value string) bool {
	if len(value) < 2 || value[0] != '"' {
		return false
	}
	end, err := scanFilterQuoted(value, 0)
	return err == nil && end == len(value)
}

func decodeFilterValue(rawValue string) (string, int, error) {
	if !filterValueIsQuoted(rawValue) {
		return rawValue, 0, nil
	}
	value := rawValue[1 : len(rawValue)-1]
	if !strings.ContainsRune(value, '\\') {
		return value, 0, nil
	}
	decoded := strings.Builder{}
	for index := 0; index < len(value); index++ {
		if value[index] != '\\' {
			decoded.WriteByte(value[index])
			continue
		}
		if index+1 >= len(value) || (value[index+1] != '\\' && value[index+1] != '"' && value[index+1] != '*') {
			return "", index + 1, fmt.Errorf("invalid quoted-value escape")
		}
		decoded.WriteByte(value[index+1])
		index++
	}
	return decoded.String(), 0, nil
}

func (p *filterParser) parseMembershipTermLeaf(offset int, field FilterField, value string) (FilterExpression, error) {
	switch field {
	case FilterFieldMember:
		if err := checkFilterMemberName(offset, value); err != nil {
			return nil, err
		}
		return &FilterMemberTerm{Names: []string{value}}, nil
	case FilterFieldCurrency:
		currency := normalizeFilterCurrency(value)
		if !values.ValidCurrencyCode(currency) {
			return nil, filterErrorf(offset,
				"currency value must use ISO 4217 or the C:: crypto prefix")
		}
		return &FilterCurrencyTerm{Currency: currency}, nil
	default:
		if !validFilterEnumValue(field, value) {
			return nil, filterErrorf(offset, "field %s has unknown value %q", field, value)
		}
		return &FilterEnumTerm{Field: field, Value: value}, nil
	}
}

func parseFilterEntityTermLeaf(offset int, valueOffset int, field FilterField, rawValue string) (FilterExpression, error) {
	value := rawValue
	quoted := filterValueIsQuoted(value)
	if quoted {
		value = value[1 : len(value)-1]
	}
	if value == "*" {
		return &FilterEntityTerm{Field: field, Scoped: true}, nil
	}
	scoped := strings.HasSuffix(value, ":*")
	if scoped {
		value = strings.TrimSuffix(value, ":*")
		if value == "" {
			return nil, filterErrorf(offset, "entity scope %q is missing a base FQN", rawValue)
		}
	}
	fqn := value
	if quoted {
		var (
			err          error
			escapeOffset int
		)
		fqn, escapeOffset, err = decodeFilterValue(`"` + value + `"`)
		if err != nil {
			return nil, filterErrorf(valueOffset+escapeOffset, "%s", err.Error())
		}
	}
	if err := checkFilterFQN(offset, fqn); err != nil {
		return nil, err
	}
	return &FilterEntityTerm{Field: field, FQN: fqn, Scoped: scoped}, nil
}

func validFilterEnumValue(field FilterField, value string) bool {
	switch field {
	case FilterFieldRole:
		return validRecordRole(RecordRole(value))
	case FilterFieldClass:
		return ValidTransactionClass(TransactionClass(value))
	case FilterFieldLifecycle:
		return validLifecycleStatus(LifecycleStatus(value))
	case FilterFieldSettlement:
		return validSettlementSummary(SettlementSummary(value))
	case FilterFieldShape:
		return validTransactionShape(TransactionShapeType(value))
	default:
		return false
	}
}

func normalizeFilterCurrency(value string) string {
	if len(value) >= 3 && strings.EqualFold(value[:3], "C::") {
		return "C::" + value[3:]
	}
	return strings.ToUpper(value)
}

func (p *filterParser) parseComparisonTermLeaf(offset int, field FilterField, op FilterCompareOp, value string) (FilterExpression, error) {
	switch field {
	case FilterFieldAmount, FilterFieldAmountUSD:
		term := &FilterDecimalTerm{Field: field, Op: op}
		currencyStart := strings.IndexFunc(value, func(character rune) bool {
			return character >= 'A' && character <= 'Z' || character >= 'a' && character <= 'z'
		})
		if currencyStart > 0 {
			if field != FilterFieldAmount {
				return nil, filterErrorf(offset, "field amount_usd does not support a currency suffix")
			}
			term.Currency = normalizeFilterCurrency(value[currencyStart:])
			if !values.ValidCurrencyCode(term.Currency) {
				return nil, filterErrorf(offset, "amount currency suffix needs three letters or C:: followed by a token")
			}
			value = value[:currencyStart]
		}
		bounds := strings.Split(value, "..")
		if len(bounds) > 2 || (len(bounds) == 2 && op != FilterCompareEqual) {
			return nil, filterErrorf(offset, "field %s interval requires =lower..upper", field)
		}
		for index, bound := range bounds {
			amount, err := filterAmount(offset, field, bound)
			if err != nil {
				return nil, err
			}
			if index == 0 {
				term.Value = amount
			} else {
				if amount.Cmp(term.Value) < 0 {
					return nil, filterErrorf(offset, "field %s interval lower bound must not exceed upper bound", field)
				}
				term.Upper = &amount
			}
		}
		return term, nil
	case FilterFieldInitiated:
		date, err := p.parseFilterCivilDate(value)
		if err != nil {
			if errors.Is(err, errFilterRelativeMagnitudeLimit) {
				return nil, filterErrorf(offset, "relative-offset magnitude must be at most %d units", maxFilterRelativeMagnitude)
			}
			return nil, filterErrorf(offset,
				"field initiated needs YYYY-MM-DD, RFC3339, or a relative offset like -30d")
		}
		return &FilterDateTerm{Op: op, Date: date}, nil
	default:
		timestamp, err := p.parseFilterInstant(value)
		if err != nil {
			if errors.Is(err, errFilterRelativeMagnitudeLimit) {
				return nil, filterErrorf(offset, "relative-offset magnitude must be at most %d units", maxFilterRelativeMagnitude)
			}
			return nil, filterErrorf(offset, "field %s needs YYYY-MM-DD, RFC3339, or a relative offset like -30d", field)
		}
		return &FilterTimestampTerm{Field: field, Op: op, Time: timestamp}, nil
	}
}

var filterRelativePattern = regexp.MustCompile(`^([+-])(\d+)(s|m|h|d|w|mo|y)$`)

var errFilterRelativeMagnitudeLimit = errors.New("filter relative-offset magnitude exceeds limit")

func parseFilterRelativeTime(value string, base time.Time) (time.Time, bool, error) {
	match := filterRelativePattern.FindStringSubmatch(value)
	if match == nil {
		return time.Time{}, false, nil
	}
	magnitude, err := strconv.Atoi(match[2])
	if err != nil || magnitude > maxFilterRelativeMagnitude {
		return time.Time{}, true, errFilterRelativeMagnitudeLimit
	}
	sign := 1
	if match[1] == "-" {
		sign = -1
	}
	switch match[3] {
	case "y":
		return base.AddDate(sign*magnitude, 0, 0), true, nil
	case "mo":
		return base.AddDate(0, sign*magnitude, 0), true, nil
	case "w":
		return base.AddDate(0, 0, sign*magnitude*7), true, nil
	case "d":
		return base.AddDate(0, 0, sign*magnitude), true, nil
	case "h":
		return base.Add(time.Duration(sign*magnitude) * time.Hour), true, nil
	case "m":
		return base.Add(time.Duration(sign*magnitude) * time.Minute), true, nil
	default:
		return base.Add(time.Duration(sign*magnitude) * time.Second), true, nil
	}
}

func (p *filterParser) parseFilterCivilDate(value string) (values.CivilDate, error) {
	if date, err := values.ParseCivilDate(value); err == nil {
		return date, nil
	}
	if instant, ok, err := parseFilterRelativeTime(value, p.now); ok {
		if err != nil {
			return values.CivilDate{}, err
		}
		return values.LocalCivilDateFromTime(instant), nil
	}
	if instant, err := time.Parse(time.RFC3339, value); err == nil {
		return values.CivilDateFromTime(instant.UTC()), nil
	}
	return values.CivilDate{}, fmt.Errorf("invalid filter civil-date value")
}

func (p *filterParser) parseFilterInstant(value string) (time.Time, error) {
	if instant, ok, err := parseFilterRelativeTime(value, p.now.UTC()); ok {
		return instant, err
	}
	if instant, err := time.Parse(time.RFC3339, value); err == nil {
		return instant.UTC(), nil
	}
	if date, err := values.ParseCivilDate(value); err == nil {
		return date.Time().UTC(), nil
	}
	return time.Time{}, fmt.Errorf("invalid filter time value")
}
