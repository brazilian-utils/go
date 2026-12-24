package date

import "time"

// holidayRule is a holiday and how its date is found in a year.
type holidayRule struct {
	name string
	// typ is the Type of the Holiday; "" stands for "national" in
	// nationalHolidays and for "state" in stateHolidays.
	typ string
	// month and day are the date of a fixed holiday. Without them (and
	// without firstSundayOf) the date is easterOffset days from Easter.
	month        time.Month
	day          int
	easterOffset int
	// firstSundayOf is the month whose first Sunday is the holiday.
	firstSundayOf time.Month
	// toNextSunday moves the holiday to the next Sunday, unless it already
	// falls on one.
	toNextSunday bool
	// toLongWeekend moves a Tuesday to the Monday before and a Thursday to
	// the Friday after.
	toLongWeekend bool
	// since is the first year of the holiday and until the first year
	// without it; 0 leaves that side open.
	since, until int
}

// fixedHolidays are the national holidays with a fixed date, each with the
// years the law in force made it one.
var fixedHolidays = []holidayRule{
	{name: "Ano novo", month: time.January, day: 1},
	{name: "Promulgação da Constituição da República", month: time.February, day: 24, until: 1931},
	{name: "Tiradentes", month: time.April, day: 21, until: 1931},
	{name: "Tiradentes", month: time.April, day: 21, since: 1933, until: 1949},
	{name: "Tiradentes", month: time.April, day: 21, since: 1951},
	{name: "Dia do trabalhador", month: time.May, day: 1, since: 1925},
	{name: "Descobrimento do Brasil", month: time.May, day: 3, until: 1931},
	{name: "Descobrimento do Brasil", month: time.May, day: 3, since: 1936, until: 1939},
	{name: "Fraternidade dos Brasileiros", month: time.May, day: 13, until: 1931},
	{name: "República, Liberdade e Independência dos Povos Americanos", month: time.July, day: 14, until: 1931},
	{name: "Promulgação da Constituição Federal", month: time.July, day: 16, since: 1936, until: 1938},
	{name: "Independência do Brasil", month: time.September, day: 7},
	{name: "Eleições gerais", month: time.October, day: 3, since: 1955, until: 1956},
	{name: "Eleições gerais", month: time.October, day: 3, since: 1958, until: 1959},
	{name: "Eleições (primeiro turno)", month: time.October, day: 3, since: 1990, until: 1991},
	{name: "Eleições (primeiro turno)", month: time.October, day: 3, since: 1994, until: 1995},
	{name: "Descobrimento da América", month: time.October, day: 12, until: 1931},
	{name: "Descobrimento da América", month: time.October, day: 12, since: 1936, until: 1938},
	{name: "Nossa Senhora Aparecida", month: time.October, day: 12, since: 1980},
	{name: "Finados", month: time.November, day: 2, until: 1949},
	{name: "Finados", month: time.November, day: 2, since: 2003},
	{name: "Proclamação da República", month: time.November, day: 15},
	{name: "Dia da Consciência Negra", month: time.November, day: 20, since: 2024},
	{name: "Natal", month: time.December, day: 25, since: 1922},
}

// movableHolidays are the holidays counted from Easter.
var movableHolidays = []holidayRule{
	{name: "Carnaval (segunda-feira)", typ: "optional", easterOffset: -48},
	{name: "Carnaval (terça-feira)", typ: "optional", easterOffset: -47},
	{name: "Sexta-feira Santa", easterOffset: -2},
	{name: "Páscoa", typ: "religious"},
	{name: "Corpus Christi", typ: "optional", easterOffset: 60},
}

// The first round of the elections, in the even years since 1998, is a
// national holiday on the first Sunday of October, except in 2020, when
// Emenda Constitucional 107 moved it.
const (
	electionHolidayName = "Eleições (primeiro turno)"
	electionSinceYear   = 1998
)

// stateHolidays are the holidays of each state, by UF. One with the name
// and the date of a national holiday takes its place.
var stateHolidays = map[string][]holidayRule{
	"AC": {
		{name: "Dia do Católico", month: time.January, day: 20, since: 2017},
		{name: "Dia do Evangélico", month: time.January, day: 23, since: 2005},
		{name: "Dia Internacional da Mulher", month: time.March, day: 8, since: 2002},
		{name: "Aniversário do Acre", month: time.June, day: 15, since: 1965},
		{name: "Dia da Amazônia", month: time.September, day: 5, since: 1969},
		{name: "Assinatura do Tratado de Petrópolis", month: time.November, day: 17, since: 1966},
	},
	"AL": {
		{name: "São João", month: time.June, day: 24, since: 1994},
		{name: "São Pedro", month: time.June, day: 29, since: 1994},
		{name: "Dia da Consciência Negra", month: time.November, day: 20, since: 1995, until: 2024},
		{name: "Emancipação Política de Alagoas", month: time.September, day: 16, since: 2011},
		{name: "Dia Estadual do Evangélico", month: time.November, day: 30, toLongWeekend: true, since: 2014},
	},
	"AP": {
		{name: "Dia de São José", month: time.March, day: 19, since: 2003},
		{name: "Dia de Cabralzinho", month: time.May, day: 15, since: 2018},
		{name: "Criação do Território Federal do Amapá", month: time.September, day: 13, since: 1992},
		{name: "Dia Estadual da Consciência Negra", month: time.November, day: 20, since: 2008, until: 2024},
	},
	"AM": {
		{name: "Elevação do Amazonas à categoria de Província", month: time.September, day: 5, since: 1978},
		{name: "Dia da Consciência Negra", month: time.November, day: 20, since: 2010, until: 2024},
		{name: "Nossa Senhora da Conceição", typ: "optional", month: time.December, day: 8, since: 1999},
	},
	"BA": {
		{name: "Independência da Bahia", month: time.July, day: 2, since: 1990},
	},
	"CE": {
		{name: "Abolição da Escravidão no Ceará", month: time.March, day: 25, since: 2012},
	},
	"DF": {
		{name: "Fundação de Brasília", month: time.April, day: 21, since: 1990},
		{name: "Corpus Christi", easterOffset: 60, since: 1990},
		{name: "Dia do Evangélico", month: time.November, day: 30, since: 1996},
	},
	"ES": {
		{name: "Nossa Senhora da Penha", easterOffset: 8, since: 2020},
	},
	"GO": {
		{name: "Fundação da Cidade de Goiás", month: time.July, day: 26, since: 1986},
		{name: "Lançamento da Pedra Fundamental de Goiânia", month: time.October, day: 24, since: 1986},
		{name: "Dia do Servidor Público", month: time.October, day: 28, since: 1986},
		{name: "Finados", month: time.November, day: 2, since: 1986, until: 2003},
	},
	"MA": {
		{name: "Adesão do Maranhão à Independência", month: time.July, day: 28, since: 1965},
		{name: "Corpus Christi", easterOffset: 60, since: 2024},
		{name: "Dia Internacional da Mulher", month: time.March, day: 8, since: 2027},
	},
	"MT": {
		{name: "Dia da Consciência Negra", month: time.November, day: 20, since: 2003, until: 2024},
	},
	"MS": {
		{name: "Criação do Estado de Mato Grosso do Sul", month: time.October, day: 11, since: 1980},
	},
	"PA": {
		{name: "Adesão do Pará à Independência", month: time.August, day: 15, since: 1997},
	},
	"PB": {
		{name: "Data Magna do Estado da Paraíba", month: time.August, day: 5, since: 2016},
		{name: "Fundação da Paraíba", month: time.August, day: 5, since: 1968, until: 2016},
		{name: "Morte de João Pessoa", month: time.July, day: 26, since: 1968, until: 2016},
	},
	"PE": {
		{name: "Revolução Pernambucana", typ: "optional", month: time.March, day: 6, since: 2008, until: 2010},
		{name: "Revolução Pernambucana", firstSundayOf: time.March, since: 2010, until: 2018},
		{name: "Revolução Pernambucana", month: time.March, day: 6, since: 2018},
	},
	"PI": {
		{name: "Dia do Piauí", month: time.October, day: 19, since: 1937},
	},
	"PR": {
		{name: "Emancipação Política do Paraná", month: time.December, day: 19, since: 1963, until: 2014},
	},
	"RJ": {
		{name: "Carnaval (terça-feira)", easterOffset: -47, since: 2009},
		{name: "São Jorge", month: time.April, day: 23, since: 2008},
		{name: "Corpus Christi", easterOffset: 60, since: 2026},
		{name: "Dia da Consciência Negra", month: time.November, day: 20, since: 2002, until: 2024},
	},
	"RN": {
		{name: "Mártires de Cunhaú e Uruaçu", month: time.October, day: 3, since: 2007},
	},
	"RS": {
		{name: "Revolução Farroupilha", month: time.September, day: 20, since: 1995},
	},
	"RO": {
		{name: "Criação do Estado de Rondônia", month: time.January, day: 4, since: 1983},
	},
	"RR": {
		{name: "Criação do Estado de Roraima", month: time.October, day: 5, since: 1992},
	},
	"SC": {
		{name: "Dia do Estado de Santa Catarina", month: time.August, day: 11, since: 2004, until: 2005},
		{name: "Dia do Estado de Santa Catarina", month: time.August, day: 11, toNextSunday: true, since: 2005},
		{name: "Dia de Santa Catarina de Alexandria", month: time.November, day: 25, since: 1997, until: 1999},
		{name: "Dia de Santa Catarina de Alexandria", month: time.November, day: 25, toNextSunday: true, since: 1999},
	},
	"SP": {
		{name: "Revolução Constitucionalista", month: time.July, day: 9, since: 1997},
		{name: "Dia da Consciência Negra", month: time.November, day: 20, since: 2023, until: 2024},
	},
	"SE": {
		{name: "Independência de Sergipe", month: time.July, day: 8, since: 1990},
		{name: "Comemoração Popular da Independência de Sergipe", month: time.October, day: 24, since: 1989, until: 2000},
	},
	"TO": {
		{name: "Autonomia do Estado do Tocantins", month: time.March, day: 18, since: 1998, until: 2009},
		{name: "Padroeira do Estado (Nossa Senhora da Natividade)", month: time.September, day: 8, since: 1994},
		{name: "Criação do Estado do Tocantins", month: time.October, day: 5, since: 1990},
	},
}
