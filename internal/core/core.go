package core

import "database/sql"

type Currency struct {
	CurrencyID  int64
	Code        string
	Description string
}

type Exchange struct {
	ExchangeID int64
	Name       string
}

type InstrumentType struct {
	InstrumentTypeID int64
	Type             string
}

type Instrument struct {
	InstrumentID   int64
	InstrumentType int64
	Symbol         string
}

type WildcatClient struct {
	db *sql.DB
}

func NewWildcatClient(db *sql.DB) *WildcatClient {
	return &WildcatClient{db}
}

func (c *WildcatClient) GetCurrency(code string) (Currency, error) {
	row := c.db.QueryRow("SELECT currency_id, code, description FROM currency WHERE code = ?;", code)
	var currency Currency
	if err := row.Scan(&currency.CurrencyID, &currency.Code, &currency.Description); err != nil {
		return currency, err
	}
	return currency, nil
}

func (c *WildcatClient) GetCurrencies() ([]Currency, error) {
	query := "SELECT currency_id, code, description FROM currency;"
	rows, err := c.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	currencies := make([]Currency, 0)
	for rows.Next() {
		var currency Currency
		if err := rows.Scan(&currency.CurrencyID, &currency.Code, &currency.Description); err != nil {
			return currencies, err
		}
		currencies = append(currencies, currency)
	}
	if err = rows.Err(); err != nil {
		return currencies, err
	}
	return currencies, nil
}

func (c *WildcatClient) GetExchange(name string) (Exchange, error) {
	row := c.db.QueryRow("SELECT exchange_id, name FROM exchange WHERE name = ?;", name)
	var exchange Exchange
	if err := row.Scan(&exchange.ExchangeID, &exchange.Name); err != nil {
		return exchange, err
	}
	return exchange, nil
}

func (c *WildcatClient) GeExchanges() ([]Exchange, error) {
	query := "SELECT exchange_id, name FROM exchange;"
	rows, err := c.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	exchanges := make([]Exchange, 0)
	for rows.Next() {
		var exchange Exchange
		if err := rows.Scan(&exchange.ExchangeID, &exchange.Name); err != nil {
			return exchanges, err
		}
		exchanges = append(exchanges, exchange)
	}
	if err = rows.Err(); err != nil {
		return exchanges, err
	}
	return exchanges, nil
}

func (c *WildcatClient) GetInstrumentTypes() ([]InstrumentType, error) {
	query := "SELECT instrument_type_id, type FROM instrument_type;"
	rows, err := c.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	instrumentTypes := make([]InstrumentType, 0)
	for rows.Next() {
		var instrumentType InstrumentType
		if err := rows.Scan(&instrumentType.InstrumentTypeID, &instrumentType.Type); err != nil {
			return instrumentTypes, err
		}
		instrumentTypes = append(instrumentTypes, instrumentType)
	}
	if err = rows.Err(); err != nil {
		return instrumentTypes, err
	}
	return instrumentTypes, nil
}

func (c *WildcatClient) GetInstrument(symbol string) (Instrument, error) {
	row := c.db.QueryRow("SELECT instrument_id, instrument_type, symbol FROM instrument WHERE symbol = ?;", symbol)
	var instrument Instrument
	if err := row.Scan(&instrument.InstrumentID, &instrument.InstrumentType, &instrument.Symbol); err != nil {
		return instrument, err
	}
	return instrument, nil
}

func (c *WildcatClient) GetInstruments() ([]Instrument, error) {
	query := "SELECT instrument_id, instrument_type, symbol FROM instrument;"
	rows, err := c.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	instruments := make([]Instrument, 0)
	for rows.Next() {
		var instrument Instrument
		if err := rows.Scan(&instrument.InstrumentID, &instrument.InstrumentType, &instrument.Symbol); err != nil {
			return instruments, err
		}
		instruments = append(instruments, instrument)
	}
	if err = rows.Err(); err != nil {
		return instruments, err
	}
	return instruments, nil
}
