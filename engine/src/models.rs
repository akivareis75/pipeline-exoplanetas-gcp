use serde::{Deserialize, Serialize};

#[derive(Debug, Deserialize, Serialize)]
pub struct DatasetPayload {
    pub id: String,
    pub star_name: String,
    pub telescope: String,
    pub storage_path: String,
}

#[derive(Debug, Clone, Copy)]
pub struct Vector3D {
    pub x: f64,
    pub y: f64,
    pub z: f64,
}

#[derive(Debug, Clone)]
pub struct CelestialBody {
    pub id: u64,
    pub mass: f64,
    pub position: Vector3D,
    pub velocity: Vector3D,
}