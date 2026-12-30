# Contribuindo / Contributing

## Português

### Tabelas de dados

As tabelas geradas têm uma linha `//go:generate` no pacote. O gerador de cada uma fica em `internal/generate`, só usa o que o módulo já usa e não faz parte da API.

Para atualizar uma tabela a partir da fonte oficial:

```sh
go generate ./<pacote>
go test ./...
```

- A fonte oficial está no campo `source` do arquivo gerado e no comentário do gerador.
- Se a fonte não mudou, o arquivo não muda.
- Se a fonte não responde, muda de formato ou vem incompleta, o gerador falha e o arquivo fica como estava.
- Não edite à mão um arquivo gerado. Confira a diferença antes de enviar: um código que sai da tabela deixa de ser válido para quem usa o pacote.

Para ver os geradores: `grep -rn "go:generate" --include="*.go" .`

## English

### Data tables

A generated table has a `//go:generate` line in its package. The generators are in `internal/generate`, use only what the module already uses and are not part of the API.

To update a table from its official source:

```sh
go generate ./<package>
go test ./...
```

- The official source is in the `source` field of the generated file and in the comment of the generator.
- When the source did not change, neither does the file.
- When the source does not answer, changes its layout or is incomplete, the generator fails and the file stays as it was.
- Do not edit a generated file by hand. Review the difference before sending it: a code that leaves the table is no longer valid for whoever uses the package.

To list the generators: `grep -rn "go:generate" --include="*.go" .`
