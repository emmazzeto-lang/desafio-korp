# Desafio Técnico - Projeto Korp 

Este repositório contém a solução completa para o desafio técnico da Korp, contemplando a criação de um serviço HTTP, infraestrutura em containers, monitoramento e provisionamento 100% automatizado.

##  Tecnologias Utilizadas
* **Golang:** Desenvolvimento da API web.
* **NGINX:** Configurado como proxy reverso (roteando a porta 80 para a 8080).
* **Docker & Docker Compose:** Containerização e orquestração da rede isolada (`bridge`).
* **Prometheus & Grafana:** Coleta de métricas e painéis de observabilidade.
* **Ansible:** Automação total do provisionamento da infraestrutura.

##  Diferenciais Implementados (Bônus)
* **Grafana Provisioning:** O dashboard do Grafana, contendo as métricas de "Disponibilidade" e "Volume de Requisições", é provisionado e configurado de forma totalmente automática via código (`dashboards.yml` e `datasources.yml`), sem necessidade de configuração manual pela interface.

##  Como Executar o Projeto

Todo o ambiente foi desenhado para subir com um único comando. Certifique-se de ter o Docker e o Ansible instalados em sua máquina Linux/WSL.

Na raiz do projeto, execute o comando:
```bash
ansible-playbook playbook.yml