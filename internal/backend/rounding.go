package backend

import protocol "ptah.run/provider-sdk/protocol/experimental"

// rounding states the conditions the host reads a table with before a column
// type change that can round or cut a value (engine.rounding, contract 26.5):
// a number put under a type that keeps fewer digits, a decimal put under an
// integer, and a timestamp put under a date.
//
// Spanner applies no such change. Its ALTER COLUMN changes a type only between
// character varying of any length and bytea, and it validates the rows first,
// failing the change rather than cutting a value (coltype.Convertible). So a
// change these conditions read is refused by the planning service after the
// read, with Spanner's reason. A host that has no conditions for an engine
// refuses every such change itself, as one whose values Ptah cannot read, and
// asks for --allow-value-rounding. With them, the host reads the rows through
// the session's read-only statements (sessions.statements): a table holding no
// value the change would round reaches the provider's refusal, and one holding
// such a value gets the host's refusal, which names the rows.
//
// Measured on the emulator behind PGAdapter 0.56.2, each condition reads as
// PostgreSQL's CAST does: 9007199254740993 changes under double precision and
// real, 1234567890.123456789 under real, bigint and numeric, 1.5 under bigint
// alone, 1234.567 under bigint and not under double precision, and 5 and 12
// under none of these types. The conditions are the ones the host states for
// its own PostgreSQL engine.
//
// No condition reads an array. Spanner refuses an array CAST (`Array casting /
// coercion is not supported`) and has no array_remove, so a round trip cannot
// read an array's elements. The host then refuses a change of an array of
// numbers unless the request to round is made, and the provider refuses it
// after that, as Spanner changes no such array.
//
// Spanner's PostgreSQL interface has no user-defined type, so every type name
// is Spanner's own, and the conditions list no built-in or catalog names.
func rounding() *protocol.EngineRounding {
	return &protocol.EngineRounding{
		Decimal:   "CAST({column} AS numeric) IS DISTINCT FROM CAST({column} AS {type})",
		Temporal:  "CAST({column} AS {domain}) IS DISTINCT FROM CAST({column} AS {type})",
		RoundTrip: "CAST({column} AS {held}) IS DISTINCT FROM CAST(CAST({column} AS {type}) AS {held})",
	}
}
