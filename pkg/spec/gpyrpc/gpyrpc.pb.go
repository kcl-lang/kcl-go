// Copyright The KCL Authors. All rights reserved.

package gpyrpc

import (
	"kcl-lang.io/lib/go/api"
)

// Message representing an external package for KCL.
// kcl main.k -E pkg_name=pkg_path
type ExternalPkg = api.ExternalPkg

// Message representing a key-value argument for KCL.
// kcl main.k -D name=value
type Argument = api.Argument

// Message representing an error.
type Error = api.Error

// Message representing a detailed error message with a position.
type Message = api.Message

// Message for ping request arguments.
type PingArgs = api.PingArgs

// Message for ping response.
type PingResult = api.PingResult

// Message for version request arguments. Empty message.
type GetVersionArgs = api.GetVersionArgs

// Message for version response.
type GetVersionResult = api.GetVersionResult

// Message for list method request arguments. Empty message.
type ListMethodArgs = api.ListMethodArgs

// Message for list method response.
type ListMethodResult = api.ListMethodResult

// Message for parse file request arguments.
type ParseFileArgs = api.ParseFileArgs

// Message for parse file response.
type ParseFileResult = api.ParseFileResult

// Message for parse program request arguments.
type ParseProgramArgs = api.ParseProgramArgs

// Message for parse program response.
type ParseProgramResult = api.ParseProgramResult

// Message for load package request arguments.
type LoadPackageArgs = api.LoadPackageArgs

// Message for load package response.
type LoadPackageResult = api.LoadPackageResult

// Message for list options response.
type ListOptionsResult = api.ListOptionsResult

// Message representing a help option.
type OptionHelp = api.OptionHelp

// Message representing a symbol in KCL.
type Symbol = api.Symbol

// Message representing a scope in KCL.
type Scope = api.Scope

// Message representing a symbol index.
type SymbolIndex = api.SymbolIndex

// Message representing a scope index.
type ScopeIndex = api.ScopeIndex

// Message for execute program request arguments.
type ExecProgramArgs = api.ExecProgramArgs

// Message for execute program response.
type ExecProgramResult = api.ExecProgramResult

// Message for format code request arguments.
type FormatCodeArgs = api.FormatCodeArgs

// Message for format code response.
type FormatCodeResult = api.FormatCodeResult

// Message for format file path request arguments.
type FormatPathArgs = api.FormatPathArgs

// Message for format file path response.
type FormatPathResult = api.FormatPathResult

// Message for lint file path request arguments.
type LintPathArgs = api.LintPathArgs

// Message for lint file path response.
type LintPathResult = api.LintPathResult

// Message for override file request arguments.
type OverrideFileArgs = api.OverrideFileArgs

// Message for override file response.
type OverrideFileResult = api.OverrideFileResult

// Message for list variables options.
type ListVariablesOptions = api.ListVariablesOptions

// Message representing a list of variables.
type VariableList = api.VariableList

// Message for list variables request arguments.
type ListVariablesArgs = api.ListVariablesArgs

// Message for list variables response.
type ListVariablesResult = api.ListVariablesResult

// Message representing a variable.
type Variable = api.Variable

// Message representing a map entry.
type MapEntry = api.MapEntry

// Message for get schema type mapping request arguments.
type GetSchemaTypeMappingArgs = api.GetSchemaTypeMappingArgs

// Message for get schema type mapping response.
type GetSchemaTypeMappingResult = api.GetSchemaTypeMappingResult

// Message for get schema type mapping under path response — covers the
// program rooted at the input paths AND all of its external dependency
// packages. See https://github.com/kcl-lang/kcl/issues/1546.
type GetSchemaTypeMappingUnderPathResult = api.GetSchemaTypeMappingUnderPathResult

// Message representing a single package's schema type mapping.
type SchemaTypes = api.SchemaTypes

// Message for validate code request arguments.
type ValidateCodeArgs = api.ValidateCodeArgs

// Message for validate code response.
type ValidateCodeResult = api.ValidateCodeResult

// Message representing a position in the source code.
type Position = api.Position

// Message for load settings files request arguments.
type LoadSettingsFilesArgs = api.LoadSettingsFilesArgs

// Message for load settings files response.
type LoadSettingsFilesResult = api.LoadSettingsFilesResult

// Message representing KCL CLI configuration.
type CliConfig = api.CliConfig

// Message representing a key-value pair.
type KeyValuePair = api.KeyValuePair

// Message for rename request arguments.
type RenameArgs = api.RenameArgs

// Message for rename response.
type RenameResult = api.RenameResult

// Message for rename code request arguments.
type RenameCodeArgs = api.RenameCodeArgs

// Message for rename code response.
type RenameCodeResult = api.RenameCodeResult

// Message for test request arguments.
type TestArgs = api.TestArgs

// Message for test response.
type TestResult = api.TestResult

// Message representing information about a single test case.
type TestCaseInfo = api.TestCaseInfo

// Message representing the line coverage of a single source file.
type FileCoverage = api.FileCoverage

// Message representing the aggregated line coverage of a test run.
type TestCoverageReport = api.TestCoverageReport

// Message representing the roll-up of a test coverage report.
type CoverageSummary = api.CoverageSummary

// Message for format test report request arguments.
type FormatTestReportArgs = api.FormatTestReportArgs

// Message for format test report response.
type FormatTestReportResult = api.FormatTestReportResult

// Message for update dependencies request arguments.
type UpdateDependenciesArgs = api.UpdateDependenciesArgs

// Message for update dependencies response.
type UpdateDependenciesResult = api.UpdateDependenciesResult

// Message for generate TOML request arguments.
type GenerateTomlArgs = api.GenerateTomlArgs

// Message for generate TOML response.
type GenerateTomlResult = api.GenerateTomlResult

// Message for generate KCL request arguments.
type GenerateKclArgs = api.GenerateKclArgs

// Message for generate KCL response.
type GenerateKclResult = api.GenerateKclResult

// Message for generate OpenAPI request arguments.
type GenerateOpenAPIArgs = api.GenerateOpenAPIArgs

// Message for generate OpenAPI response.
type GenerateOpenAPIResult = api.GenerateOpenAPIResult

// Message for generate proto request arguments.
type GenerateProtoArgs = api.GenerateProtoArgs

// Message for generate proto response.
type GenerateProtoResult = api.GenerateProtoResult

// Message for generate Rust request arguments.
type GenerateRustArgs = api.GenerateRustArgs

// Message for generate Rust response.
type GenerateRustResult = api.GenerateRustResult

// Message for generate Python request arguments.
type GeneratePythonArgs = api.GeneratePythonArgs

// Message for generate Python response.
type GeneratePythonResult = api.GeneratePythonResult

// Message for generate Go request arguments.
type GenerateGoArgs = api.GenerateGoArgs

// Message for generate Go response.
type GenerateGoResult = api.GenerateGoResult

// Message for generate Java request arguments.
type GenerateJavaArgs = api.GenerateJavaArgs

// Message for generate Java response.
type GenerateJavaResult = api.GenerateJavaResult

// Message for generate TypeScript request arguments.
type GenerateTypeScriptArgs = api.GenerateTypeScriptArgs

// Message for generate TypeScript response.
type GenerateTypeScriptResult = api.GenerateTypeScriptResult

// Message for generate documentation request arguments.
type GenerateDocArgs = api.GenerateDocArgs

// Message for generate documentation response.
type GenerateDocResult = api.GenerateDocResult

// Message representing a KCL type.
type KclType = api.KclType

// Message representing a KCL function type.
type FunctionType = api.FunctionType

// Message representing a KCL function parameter type.
type Parameter = api.Parameter

// Message representing a KCL schema index signature.
type IndexSignature = api.IndexSignature

// Message representing a decorator in KCL.
type Decorator = api.Decorator

// Message representing an example in KCL.
type Example = api.Example
