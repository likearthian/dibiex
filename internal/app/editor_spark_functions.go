package app

// Full Apache Spark SQL built-in function names (https://spark.apache.org/docs/latest/api/sql/index.html).
const sparkSQLFunctions = "" +
	// Aggregate
	"ANY ANY_VALUE APPROX_COUNT_DISTINCT APPROX_PERCENTILE ARRAY_AGG AVG BIT_AND BIT_OR BIT_XOR BOOL_AND BOOL_OR COLLECT_LIST COLLECT_SET CORR COUNT COUNT_IF COUNT_MIN_SKETCH COVAR_POP COVAR_SAMP EVERY FIRST FIRST_VALUE GROUPING GROUPING_ID HISTOGRAM_NUMERIC HLL_SKETCH_AGG HLL_UNION_AGG KURTOSIS LAST LAST_VALUE MAX MAX_BY MEAN MEDIAN MIN MIN_BY MODE PERCENTILE PERCENTILE_APPROX PERCENTILE_CONT PERCENTILE_DISC REGR_AVGX REGR_AVGY REGR_COUNT REGR_INTERCEPT REGR_R2 REGR_SLOPE REGR_SXX REGR_SXY REGR_SYY SKEWNESS SOME STD STDDEV STDDEV_POP STDDEV_SAMP SUM TRY_AVG TRY_SUM VAR_POP VAR_SAMP VARIANCE" +
	// Array & Collection
	" AGGREGATE ARRAY ARRAY_APPEND ARRAY_COMPACT ARRAY_CONTAINS ARRAY_DISTINCT ARRAY_EXCEPT ARRAY_INSERT ARRAY_INTERSECT ARRAY_JOIN ARRAY_MAX ARRAY_MIN ARRAY_POSITION ARRAY_PREPEND ARRAY_REMOVE ARRAY_REPEAT ARRAY_SIZE ARRAY_SORT ARRAY_UNION ARRAYS_OVERLAP ARRAYS_ZIP CARDINALITY CONCAT ELEMENT_AT EXISTS FILTER FLATTEN FORALL GET REDUCE REVERSE SEQUENCE SHUFFLE SIZE SLICE SORT_ARRAY TRANSFORM TRY_ELEMENT_AT ZIP_WITH" +
	// Map
	" MAP MAP_CONCAT MAP_CONTAINS_KEY MAP_ENTRIES MAP_FILTER MAP_FROM_ARRAYS MAP_FROM_ENTRIES MAP_KEYS MAP_VALUES MAP_ZIP_WITH STR_TO_MAP TRANSFORM_KEYS TRANSFORM_VALUES" +
	// Struct
	" NAMED_STRUCT STRUCT" +
	// Generator
	" EXPLODE EXPLODE_OUTER INLINE INLINE_OUTER POSEXPLODE POSEXPLODE_OUTER STACK" +
	// Date & Timestamp
	" ADD_MONTHS CONVERT_TIMEZONE CURDATE CURRENT_DATE CURRENT_TIMESTAMP CURRENT_TIMEZONE DATE_ADD DATE_DIFF DATE_FORMAT DATE_FROM_UNIX_DATE DATE_PART DATE_SUB DATE_TRUNC DATEADD DATEDIFF DAY DAYNAME DAYOFMONTH DAYOFWEEK DAYOFYEAR EXTRACT FROM_UNIXTIME FROM_UTC_TIMESTAMP HOUR LAST_DAY LOCALTIMESTAMP MAKE_DATE MAKE_DT_INTERVAL MAKE_INTERVAL MAKE_TIMESTAMP MAKE_TIMESTAMP_LTZ MAKE_TIMESTAMP_NTZ MAKE_YM_INTERVAL MINUTE MONTH MONTHS_BETWEEN NEXT_DAY NOW QUARTER SECOND SESSION_WINDOW TIMESTAMP_MICROS TIMESTAMP_MILLIS TIMESTAMP_SECONDS TO_DATE TO_TIMESTAMP TO_TIMESTAMP_LTZ TO_TIMESTAMP_NTZ TO_UNIX_TIMESTAMP TO_UTC_TIMESTAMP TRUNC TRY_TO_TIMESTAMP UNIX_DATE UNIX_MICROS UNIX_MILLIS UNIX_SECONDS UNIX_TIMESTAMP WEEKDAY WEEKOFYEAR WINDOW WINDOW_TIME YEAR" +
	// String & Regexp
	" ASCII BASE64 BIT_LENGTH BTRIM CHAR CHAR_LENGTH CHARACTER_LENGTH CHR CONCAT_WS CONTAINS DECODE ELT ENCODE ENDSWITH FIND_IN_SET FORMAT_NUMBER FORMAT_STRING INITCAP INSTR LCASE LEFT LEN LENGTH LEVENSHTEIN LOCATE LOWER LPAD LTRIM MASK OCTET_LENGTH OVERLAY PARSE_URL POSITION PRINTF REGEXP REGEXP_COUNT REGEXP_EXTRACT REGEXP_EXTRACT_ALL REGEXP_INSTR REGEXP_LIKE REGEXP_REPLACE REGEXP_SUBSTR REPEAT REPLACE RIGHT RLIKE RPAD RTRIM SENTENCES SOUNDEX SPACE SPLIT SPLIT_PART STARTSWITH SUBSTR SUBSTRING SUBSTRING_INDEX TO_BINARY TO_CHAR TO_NUMBER TO_VARCHAR TRANSLATE TRIM TRY_TO_BINARY TRY_TO_NUMBER UCASE UNBASE64 UPPER URL_DECODE URL_ENCODE" +
	// JSON, CSV & XML
	" FROM_CSV FROM_JSON FROM_XML GET_JSON_OBJECT JSON_ARRAY_LENGTH JSON_OBJECT_KEYS JSON_TUPLE SCHEMA_OF_CSV SCHEMA_OF_JSON SCHEMA_OF_XML TO_CSV TO_JSON TO_XML XPATH XPATH_BOOLEAN XPATH_DOUBLE XPATH_FLOAT XPATH_INT XPATH_LONG XPATH_NUMBER XPATH_SHORT XPATH_STRING" +
	// Conditional, Null & Predicate
	" COALESCE EQUAL_NULL IF IFF IFNULL ISNAN ISNOTNULL ISNULL NANVL NULLIF NVL NVL2" +
	// Math & Numeric
	" ABS ACOS ACOSH ASIN ASINH ATAN ATAN2 ATANH BIN BROUND CBRT CEIL CEILING CONV COS COSH COT CSC DEGREES DIV E EXP EXPM1 FACTORIAL FLOOR GREATEST HEX HYPOT LEAST LN LOG LOG10 LOG1P LOG2 MOD NEGATIVE PI PMOD POSITIVE POW POWER RADIANS RAND RANDN RANDOM RINT ROUND SEC SHIFTLEFT SHIFTRIGHT SHIFTRIGHTUNSIGNED SIGN SIGNUM SIN SINH SQRT TAN TANH TRY_ADD TRY_DIVIDE TRY_MULTIPLY TRY_SUBTRACT UNHEX WIDTH_BUCKET" +
	// Bitwise & Bitmap
	" BIT_COUNT BIT_GET BITMAP_BIT_POSITION BITMAP_BUCKET_NUMBER BITMAP_CONSTRUCT_AGG BITMAP_COUNT BITMAP_OR_AGG GETBIT" +
	// Hash & Crypto
	" AES_DECRYPT AES_ENCRYPT CRC32 HASH MD5 SHA SHA1 SHA2 TRY_AES_DECRYPT XXHASH64" +
	// Window
	" CUME_DIST DENSE_RANK LAG LEAD NTH_VALUE NTILE PERCENT_RANK RANK ROW_NUMBER" +
	// Cast, Type & Misc
	" ASSERT_TRUE BIGINT BINARY BOOLEAN CAST CURRENT_CATALOG CURRENT_DATABASE CURRENT_SCHEMA CURRENT_USER DATE DECIMAL DOUBLE FLOAT HLL_SKETCH_ESTIMATE HLL_UNION INPUT_FILE_BLOCK_LENGTH INPUT_FILE_BLOCK_START INPUT_FILE_NAME INT JAVA_METHOD MONOTONICALLY_INCREASING_ID RAISE_ERROR REFLECT SMALLINT SPARK_PARTITION_ID STRING TIMESTAMP TINYINT TRY_CAST TYPEOF USER UUID VERSION"

func addSparkSQLSignatures(add func(name, params, description string), functions map[string]sqlFunctionSignature) {
	// Conditional / Null
	add("IF", "condition|true_result|else_result", "Chooses a result based on a condition.")
	add("IFF", "condition|true_result|else_result", "Synonym for IF; chooses a result based on a condition.")
	add("IFNULL", "value|fallback", "Returns the fallback when value is NULL.")
	add("NVL", "value|fallback", "Returns the fallback when value is NULL.")
	add("NVL2", "value|not_null_result|null_result", "Returns not_null_result when value is not NULL, otherwise null_result.")
	add("NANVL", "value|fallback", "Returns fallback when value is NaN, otherwise value.")
	add("EQUAL_NULL", "expr1|expr2", "Returns TRUE if both expressions are equal or both are NULL.")
	add("ISNULL", "expr", "Returns TRUE if expr is NULL.")
	add("ISNOTNULL", "expr", "Returns TRUE if expr is not NULL.")
	add("ISNAN", "expr", "Returns TRUE if expr is NaN.")

	// String & Regexp
	add("CONCAT", "value|...", "Concatenates strings or arrays.")
	add("CONCAT_WS", "separator|value|...", "Concatenates values with a separator, skipping NULL values.")
	add("SPLIT", "string|regex|[limit]", "Splits a string around matches of a regular expression.")
	add("SPLIT_PART", "string|delimiter|part_num", "Splits string by delimiter and returns the requested 1-based part.")
	add("SUBSTRING", "value|start|[length]", "Returns part of a string; positions start at 1.")
	add("SUBSTRING_INDEX", "string|delim|count", "Returns the substring before count occurrences of delim.")
	add("REGEXP_EXTRACT", "string|regexp|[idx]", "Extracts a capture group matching a regular expression.")
	add("REGEXP_EXTRACT_ALL", "string|regexp|[idx]", "Extracts all matches of a regular expression capture group into an array.")
	add("REGEXP_REPLACE", "string|regexp|replacement|[position]", "Replaces substrings matching a regular expression.")
	add("REGEXP_LIKE", "string|regexp", "Tests whether a regular expression matches the string.")
	add("REGEXP_COUNT", "string|regexp", "Returns the number of times regexp matches string.")
	add("REGEXP_INSTR", "string|regexp|[idx]", "Returns the 1-based position of the first regexp match.")
	add("REGEXP_SUBSTR", "string|regexp", "Returns the first substring matching regexp.")
	add("LPAD", "string|len|[pad]", "Left-pads string to length len.")
	add("RPAD", "string|len|[pad]", "Right-pads string to length len.")
	add("INSTR", "string|substr", "Returns the 1-based position of the first occurrence of substr.")
	add("LOCATE", "substr|string|[pos]", "Returns the 1-based position of substr in string starting at pos.")
	add("FORMAT_STRING", "format|arg|...", "Formats arguments in printf-style.")
	add("FORMAT_NUMBER", "number|decimals_or_format", "Formats a number with grouping and decimal places.")
	add("TRANSLATE", "input|from|to", "Translates characters in input from from to to.")
	add("STARTSWITH", "string|prefix", "Returns TRUE if string starts with prefix.")
	add("ENDSWITH", "string|suffix", "Returns TRUE if string ends with suffix.")
	add("CONTAINS", "string|substr", "Returns TRUE if string contains substr.")
	add("PARSE_URL", "url|part|[key]", "Extracts a part from a URL.")

	// Generator
	add("EXPLODE", "collection", "Separates elements of an array or map into multiple rows.")
	add("EXPLODE_OUTER", "collection", "Like EXPLODE, preserving a NULL row when the collection is empty or NULL.")
	add("POSEXPLODE", "collection", "Separates elements of an array or map into rows with 0-based positions.")
	add("POSEXPLODE_OUTER", "collection", "Like POSEXPLODE, preserving a NULL row when the collection is empty or NULL.")
	add("INLINE", "array_of_structs", "Explodes an array of structs into a table of their fields.")
	add("INLINE_OUTER", "array_of_structs", "Like INLINE, preserving a NULL row when the array is empty or NULL.")
	add("STACK", "n|expr1|...", "Separates expressions into n rows.")

	// Array & Higher-order
	add("SIZE", "collection", "Returns the number of elements in an array or map.")
	add("ARRAY", "expr|...", "Creates an array from the given elements.")
	add("ARRAY_CONTAINS", "array|value", "Returns TRUE if the array contains the value.")
	add("ARRAY_DISTINCT", "array", "Removes duplicate values from an array.")
	add("ARRAY_JOIN", "array|delimiter|[null_replacement]", "Concatenates array elements using a delimiter.")
	add("ARRAY_POSITION", "array|value", "Returns the 1-based position of the first matching element, or 0.")
	add("ARRAY_REMOVE", "array|element", "Removes all occurrences of element from the array.")
	add("ARRAY_SORT", "array|[comparator]", "Sorts the input array in ascending order or by a lambda comparator.")
	add("ARRAY_EXCEPT", "array1|array2", "Returns elements in array1 but not in array2, without duplicates.")
	add("ARRAY_INTERSECT", "array1|array2", "Returns elements present in both arrays, without duplicates.")
	add("ARRAY_UNION", "array1|array2", "Returns the union of both arrays without duplicates.")
	add("ARRAYS_OVERLAP", "array1|array2", "Returns TRUE if array1 and array2 share at least one non-NULL element.")
	add("ARRAYS_ZIP", "array1|...", "Merges arrays element-wise into an array of structs.")
	add("FLATTEN", "array_of_arrays", "Transforms an array of arrays into a single array.")
	add("ELEMENT_AT", "collection|index_or_key", "Returns the 1-based array element or map value for a key.")
	add("TRY_ELEMENT_AT", "collection|index_or_key", "Like ELEMENT_AT, returning NULL for out-of-bounds indices.")
	add("GET", "array|index", "Returns the 0-based element of an array, or NULL if out of bounds.")
	add("SLICE", "array|start|length", "Returns a subset of the array starting at 1-based index start.")
	add("SORT_ARRAY", "array|[ascending]", "Sorts the input array in ascending or descending order.")
	add("SEQUENCE", "start|stop|[step]", "Generates an array of elements from start to stop.")
	add("TRANSFORM", "array|func", "Transforms elements in an array using a lambda function.")
	add("FILTER", "array|func", "Filters elements in an array using a lambda predicate.")
	add("EXISTS", "array|func", "Tests whether a lambda predicate holds for at least one element.")
	add("FORALL", "array|func", "Tests whether a lambda predicate holds for every element.")
	add("AGGREGATE", "array|start|merge|[finish]", "Reduces an array to a single value using lambda functions.")
	add("REDUCE", "array|start|merge|[finish]", "Reduces an array to a single value using lambda functions.")
	add("ZIP_WITH", "left|right|func", "Merges two arrays element-wise using a lambda function.")

	// Struct, Map & JSON
	add("STRUCT", "col1|...", "Creates a struct with the given field values.")
	add("NAMED_STRUCT", "name1|val1|...", "Creates a struct with the given field names and values.")
	add("MAP", "key1|val1|...", "Creates a map with the given key/value pairs.")
	add("MAP_KEYS", "map", "Returns an unordered array of the map's keys.")
	add("MAP_VALUES", "map", "Returns an unordered array of the map's values.")
	add("MAP_ENTRIES", "map", "Returns an unordered array of all entries in the map.")
	add("MAP_FROM_ARRAYS", "keys|values", "Creates a map from a pair of key and value arrays.")
	add("MAP_FILTER", "map|func", "Filters map entries using a lambda predicate (k, v) -> bool.")
	add("TRANSFORM_KEYS", "map|func", "Transforms map keys using a lambda function (k, v) -> new_k.")
	add("TRANSFORM_VALUES", "map|func", "Transforms map values using a lambda function (k, v) -> new_v.")
	add("STR_TO_MAP", "text|[pair_delim]|[key_value_delim]", "Splits text into a map of key-value pairs.")
	add("GET_JSON_OBJECT", "json|path", "Extracts a JSON object from a JSON string at the given path.")
	add("FROM_JSON", "json|schema|[options]", "Parses a JSON string into a struct, array, or map.")
	add("TO_JSON", "expression|[options]", "Converts a struct, array, or map into a JSON string.")
	add("JSON_TUPLE", "json|key1|...", "Extracts multiple top-level JSON fields as separate columns.")
	add("SCHEMA_OF_JSON", "json|[options]", "Infers the Spark SQL schema string from a JSON literal.")

	// Aggregate
	add("COLLECT_LIST", "expression", "Collects values into an array, keeping duplicates.")
	add("COLLECT_SET", "expression", "Collects unique values into an array.")
	add("COUNT_IF", "condition", "Counts TRUE conditions.")
	add("APPROX_COUNT_DISTINCT", "expression|[rsd]", "Returns the estimated cardinality using HyperLogLog++.")
	add("APPROX_PERCENTILE", "col|percentage|[accuracy]", "Returns the approximate percentile of a numeric column.")
	add("PERCENTILE", "col|percentage|[frequency]", "Returns the exact percentile of a numeric column.")
	add("PERCENTILE_APPROX", "col|percentage|[accuracy]", "Returns the approximate percentile of a numeric column.")
	add("FIRST", "expression|[ignore_nulls]", "Returns the first value in a group.")
	add("LAST", "expression|[ignore_nulls]", "Returns the last value in a group.")
	add("MAX_BY", "x|y", "Returns the value of x associated with the maximum value of y.")
	add("MIN_BY", "x|y", "Returns the value of x associated with the minimum value of y.")

	// Date & Timestamp
	add("DATE_TRUNC", "format|timestamp", "Truncates a timestamp to the specified unit.")
	add("DATE_FORMAT", "timestamp|format", "Formats a date or timestamp using a Spark datetime pattern.")
	add("TO_DATE", "expression|[format]", "Parses a date from a string or timestamp.")
	add("TO_TIMESTAMP", "expression|[format]", "Parses a timestamp from a string.")
	add("FROM_UNIXTIME", "unix_time|[format]", "Formats a Unix epoch timestamp in seconds.")
	add("UNIX_TIMESTAMP", "[time]|[format]", "Returns the Unix timestamp in seconds.")
	add("FROM_UTC_TIMESTAMP", "timestamp|timezone", "Interprets a UTC timestamp as a timestamp in the given timezone.")
	add("TO_UTC_TIMESTAMP", "timestamp|timezone", "Interprets a timestamp in the given timezone as a UTC timestamp.")
	add("CONVERT_TIMEZONE", "[source_tz]|target_tz|timestamp", "Converts a timestamp from one timezone to another.")
	add("DATEDIFF", "end_date|start_date", "Returns the number of days from start_date to end_date.")
	add("DATE_DIFF", "end_date|start_date", "Returns the number of days from start_date to end_date.")
	add("DATE_ADD", "start_date|days", "Returns the date that is days after start_date.")
	add("DATE_SUB", "start_date|days", "Returns the date that is days before start_date.")
	add("ADD_MONTHS", "start_date|months", "Returns the date that is months after start_date.")
	add("MONTHS_BETWEEN", "timestamp1|timestamp2|[round_off]", "Returns the number of months between two timestamps.")
	add("LAST_DAY", "date", "Returns the last day of the month containing date.")
	add("NEXT_DAY", "start_date|day_of_week", "Returns the first date later than start_date matching day_of_week.")
	add("TRUNC", "date|format", "Truncates a date to the specified unit (e.g. 'YEAR', 'MONTH').")
	add("MAKE_DATE", "year|month|day", "Creates a date from year, month, and day fields.")

	// Type / Cast
	add("TYPEOF", "expression", "Returns the Spark SQL data type string of an expression.")
	add("TRY_CAST", "expression|type", "Converts an expression to a type, returning NULL on cast failure.")
	tryCast := functions["TRY_CAST"]
	tryCast.separator = " AS "
	functions["TRY_CAST"] = tryCast
}
