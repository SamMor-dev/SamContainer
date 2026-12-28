# Third-Party Notices

O **SamContainer** é licenciado sob a **MIT License** (consulte o arquivo [LICENSE](./LICENSE)).  
Abaixo estão as atribuições e licenças dos componentes de terceiros utilizados ou invocados por este projeto.

---

## 1. Go (Standard Library & Toolchain)
- **Licença:** BSD 3-Clause License
- **Copyright:** Copyright (c) 2009 The Go Authors. All rights reserved.
- **Site:** https://go.dev/LICENSE

## 2. Fyne v2 (`fyne.io/fyne/v2`)
- **Licença:** BSD 3-Clause License
- **Copyright:** Copyright (c) 2018-2026 Fyne.io Developers. All rights reserved.
- **Site:** https://github.com/fyne-io/fyne/blob/master/LICENSE

> A distribuição do binário `samcontainer-gui` inclui código compilado de Fyne v2 e de suas dependências diretas e transitivas registradas em `go.mod` / `go.sum`.  
> As condições da BSD 3-Clause exigem manter o aviso de copyright, a lista de condições e o aviso de isenção de garantia, além de não usar o nome dos autores para endossar produtos derivados sem permissão prévia.

## 3. Podman (Runtime Externo)
- **Licença:** Apache License 2.0
- **Copyright:** Red Hat, Inc. / Containers Organization
- **Site:** https://github.com/containers/podman/blob/main/LICENSE

> O **Podman** **não** é compilado nem redistribuído dentro dos binários do SamContainer; ele é invocado como processo externo do sistema operacional via `os/exec`.

---

## Resumo da BSD 3-Clause (aplicada a Go e Fyne v2)

Redistribution and use in source and binary forms, with or without modification, are permitted provided that the following conditions are met:

1. Redistributions of source code must retain the above copyright notice, this list of conditions and the following disclaimer.
2. Redistributions in binary form must reproduce the above copyright notice, this list of conditions and the following disclaimer in the documentation and/or other materials provided with the distribution.
3. Neither the name of the copyright holder nor the names of its contributors may be used to endorse or promote products derived from this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

---

## Integridade Clean-Room

- Este projeto foi desenvolvido de forma independente em Go.
- Nenhum código-fonte, script shell ou recurso de projetos licenciados sob GPL/LGPL foi copiado ou derivado.
