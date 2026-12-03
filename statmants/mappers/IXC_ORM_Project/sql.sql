CREATE TABLE IF NOT EXISTS exibicao_padrao(
    id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    descricao VARCHAR(20) UNIQUE 
);

INSERT INTO exibicao_padrao(descricao) VALUES ('Habilitar'), ('Esconder');

CREATE TABLE IF NOT EXISTS exibicao_campos(
    id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    descricao VARCHAR(20) UNIQUE
);

INSERT INTO exibicao_campos(descricao) VALUES ('Habilitar'), ('Somente leitura'), ('Esconder');

CREATE TABLE IF NOT EXISTS autenticacao_dois_fatores(
    id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    descricao VARCHAR(20) UNIQUE
);

INSERT INTO autenticacao_dois_fatores(descricao) VALUES ('Sim'), ('Não'), ('Padrão');

CREATE TABLE IF NOT EXISTS grupos_de_usuarios (
    id INT NOT NULL PRIMARY KEY,
    grupo VARCHAR(255),
    descricao TEXT,
    filtrar_filiais BOOLEAN,
    ativo BOOLEAN,
    menu_id INT,
    CONSTRAINT fk_menu
    FOREIGN KEY (menu_id)
    REFERENCES exibicao_padrao(id),
    botoes_id INT,
    CONSTRAINT fk_botoes
    FOREIGN KEY (botoes_id)
    REFERENCES exibicao_padrao(id),
    campos_id INT,
    CONSTRAINT kf_campos
    FOREIGN KEY (campos_id)
    REFERENCES exibicao_campos(id),
    botoes_grid CHAR,
    redes TEXT,
    horario_comeco TIME,
    horario_fim TIME,
    horarios VARCHAR(25)
        GENERATED ALWAYS AS (
            CONCAT(
                horario_comeco, ' - ', horario_fim
            )
        ) STORED,
    fa_obrigatoria_id INT,
    CONSTRAINT fk_autenticacao_dois_fatores
    FOREIGN KEY (fa_obrigatoria_id)
    REFERENCES autenticacao_dois_fatores(id)  
);

"q9VF)<Q_{&X1W9z?nD8