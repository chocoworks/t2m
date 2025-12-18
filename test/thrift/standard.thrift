include "base.thrift"

namespace go tutorial

// Define custom types
typedef i32 MyInteger

// Define constants
const i32 INT32CONSTANT = 9853
const map<string,string> MAPCONSTANT = {'hello':'world', 'goodnight':'moon'}

// Define an enumeration
enum Operation {
  ADD = 1,
  SUBTRACT = 2,
  MULTIPLY = 3,
  DIVIDE = 4,
}

// Define a struct (similar to a class in other languages)
struct Work {
  1: i32 num1 = 0,
  2: i32 num2(go.tag = "json:\"num2\""),
  3: Operation op,
  4: optional string comment,
  5: required i16 int16,

  255: optional base.Base base,
}

