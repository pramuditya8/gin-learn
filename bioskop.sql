CREATE DATABASE bioskop_db;

CREATE TABLE bioskop (
    id INT PRIMARY KEY,
    nama VARCHAR(255) NOT NULL,
    lokasi VARCHAR(255) NOT NULL,
    rating FLOAT
);