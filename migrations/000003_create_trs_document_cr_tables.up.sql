-- Migration: Create tables for DocumentCR (TRS module)
-- Tables: trs_document_cr, trs_pic, trs_approval, trs_review

-- Tabel utama document change request
CREATE TABLE IF NOT EXISTS trs_document_cr (
    id              BIGSERIAL PRIMARY KEY,
    doc_number      VARCHAR(50)  NOT NULL,
    subject         VARCHAR(500) NOT NULL,
    requester_name  VARCHAR(255) NOT NULL,
    requester_nik   VARCHAR(50)  NOT NULL,
    doc_status      VARCHAR(50)  NOT NULL DEFAULT 'draft',
    created_at      TIMESTAMP    NOT NULL DEFAULT NOW()
);

-- Tabel PIC (Person In Charge)
CREATE TABLE IF NOT EXISTS trs_pic (
    id          BIGSERIAL PRIMARY KEY,
    doc_cr_id   BIGINT       NOT NULL REFERENCES trs_document_cr(id) ON DELETE CASCADE,
    pic_name    VARCHAR(255) NOT NULL,
    pic_nik     VARCHAR(50)  NOT NULL,
    department  VARCHAR(100) NOT NULL,
    status      VARCHAR(50)  NOT NULL DEFAULT 'pending',
    created_at  TIMESTAMP    NOT NULL DEFAULT NOW()
);

-- Tabel Approval
CREATE TABLE IF NOT EXISTS trs_approval (
    id              BIGSERIAL PRIMARY KEY,
    doc_cr_id       BIGINT       NOT NULL REFERENCES trs_document_cr(id) ON DELETE CASCADE,
    approval_name   VARCHAR(255) NOT NULL,
    approval_nik    VARCHAR(50)  NOT NULL,
    department      VARCHAR(100) NOT NULL,
    status          VARCHAR(50)  NOT NULL DEFAULT 'pending',
    created_at      TIMESTAMP    NOT NULL DEFAULT NOW()
);

-- Tabel Review
CREATE TABLE IF NOT EXISTS trs_review (
    id              BIGSERIAL PRIMARY KEY,
    doc_cr_id       BIGINT       NOT NULL REFERENCES trs_document_cr(id) ON DELETE CASCADE,
    review_name     VARCHAR(255) NOT NULL,
    review_nik      VARCHAR(50)  NOT NULL,
    department      VARCHAR(100) NOT NULL,
    status          VARCHAR(50)  NOT NULL DEFAULT 'pending',
    created_at      TIMESTAMP    NOT NULL DEFAULT NOW()
);

-- Indexes untuk performa query
CREATE INDEX IF NOT EXISTS idx_trs_pic_doc_cr_id       ON trs_pic(doc_cr_id);
CREATE INDEX IF NOT EXISTS idx_trs_pic_pic_nik         ON trs_pic(pic_nik);
CREATE INDEX IF NOT EXISTS idx_trs_approval_doc_cr_id  ON trs_approval(doc_cr_id);
CREATE INDEX IF NOT EXISTS idx_trs_approval_nik        ON trs_approval(approval_nik);
CREATE INDEX IF NOT EXISTS idx_trs_review_doc_cr_id    ON trs_review(doc_cr_id);
CREATE INDEX IF NOT EXISTS idx_trs_document_cr_created ON trs_document_cr(created_at DESC);
